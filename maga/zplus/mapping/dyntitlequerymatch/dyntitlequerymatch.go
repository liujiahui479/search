package dyntitlequerymatch

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type DynTitleQueryMatch struct {
	*mapping.Paginator

	rdb        redis.Client
	limitNumKV db.KV[zplusUser.AbID, int]
	blackLit   []string
}

func NewDynTitleQueryMatch(name string, config map[string]string, rdb redis.Client, limitNumKV db.KV[zplusUser.AbID, int], blackLit []string) *DynTitleQueryMatch {
	res := &DynTitleQueryMatch{
		Paginator:  mapping.NewPaginator(name, config),
		rdb:        rdb,
		limitNumKV: limitNumKV,
		blackLit:   blackLit,
	}
	res.Func = res.bizMapping
	return res
}

func (r *DynTitleQueryMatch) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	query := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query
	if r.isBlackQuery(query) {
		return items, nil
	}

	keys := make([]string, 0, len(items))
	for _, item := range items {
		titles := zplusItem.ZplusItem3(item).Titles
		for _, title := range titles {
			if title.IsDynamic == 1 {
				keys = append(keys, title.ID)
			}
		}
	}
	if len(keys) == 0 {
		return items, nil
	}

	titleCpmMap := make(map[string]int64, 0)
	resp, err := r.rdb.MGet(ctx, keys...).Result()
	if err != nil || len(resp) != len(keys) {
		return items, fmt.Errorf("redis mget error: %w", err)
	}

	for i, v := range resp {
		cpm := int64(0)
		switch data := v.(type) {
		case nil:
		case string:
			cpm, _ = strconv.ParseInt(data, 10, 64)
		}
		key := keys[i]
		titleCpmMap[key] = cpm
	}

	totalItem := 0
	hasDynamicTitle := 0
	for _, item := range items {
		totalItem += 1
		val := zplusItem.ZplusItem3(item)
		if val.Creative.HasSearchDynamicTitle() {
			hasDynamicTitle += 1

			newSearchDynamicTitles := make([]*zplusItem.Title, 0, len(val.Titles))
			sortStructList := make([]sortStruct, 0, len(val.Titles))
			for _, dt := range val.Titles {

				if dt.IsDynamic == 0 {
					newSearchDynamicTitles = append(newSearchDynamicTitles, dt)
					continue
				}

				tmp := getMatchCount(query, dt.Title)
				cpm := int64(0)
				if v, ok := titleCpmMap[dt.ID]; ok {
					cpm = v
				}
				sortStructList = append(sortStructList, sortStruct{
					dt,
					dt.ID,
					tmp,
					cpm,
				})
			}

			sort.Slice(sortStructList, func(i, j int) bool {
				if sortStructList[i].matchNumber > sortStructList[j].matchNumber {
					return true
				} else if sortStructList[i].matchNumber == sortStructList[j].matchNumber {
					if sortStructList[i].cpm > sortStructList[j].cpm {
						return true
					}
				}
				return false
			})

			limit, err := r.limitNumKV.Get(ctx, zplusUser.ZplusUser3(user).AbID)
			if err != nil {
				log.Errorf(ctx, "get limit num error: %s", err.Error())
			}
			for i := 0; i < len(sortStructList) && i < limit; i++ {
				temp := sortStructList[i]
				newSearchDynamicTitles = append(newSearchDynamicTitles, temp.dynamicTitle)
			}

			val.Titles = newSearchDynamicTitles
		}

	}
	statsd.Count(fmt.Sprintf(statsdRelateEachCount, "hasDynamicTitle_ratio", "0"), int64(100*hasDynamicTitle/totalItem))

	return items, nil
}

func (r *DynTitleQueryMatch) isBlackQuery(query string) bool {
	for _, blackQuery := range r.blackLit {
		if strings.Contains(blackQuery, query) {
			return true
		}
	}
	return false
}

//nolint:mnd
func getMatchCount(query string, title string) int {
	mapQuery := make(map[rune]struct{}, 50)
	for _, c := range query {
		mapQuery[c] = struct{}{}
	}
	mapTitle := make(map[rune]struct{}, 50)
	match := 0
	for _, c := range title {
		if _, find := mapTitle[c]; find {
			continue
		}
		mapTitle[c] = struct{}{}
		if _, find := mapQuery[c]; find {
			match += 1
		}
	}
	return match
}

//nolint:stylecheck
type sortStruct struct {
	dynamicTitle *zplusItem.Title
	titleId      string
	matchNumber  int
	cpm          int64
}

const (
	statsdRelateEachCount string = "zplus_engine.search.relate_each_count.%s.%s"
)
