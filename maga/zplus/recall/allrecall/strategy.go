package allrecall

import (
	"math/rand"
	"sort"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/recalldeliverdb"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	recallLevelMaxTruncateNum = 6000
	recallLevel5TruncateNum   = 400
	topstoryZoneID            = 9999
)

func (l *AllRecallLogic) buildTargeting(reqCtx *model.FrameRequestContext, frameUser *model.FrameUser) *md.Targeting {
	bizCtx := reqCtx.GetBizContext()
	bizUser := frameUser.GetBizUser()

	var target md.Targeting

	if bizUser.Area != "" {
		target.AreaMap = map[string]struct{}{
			bizUser.Area:                             {},
			md.GetLocationProvinceCode(bizUser.Area): {},
		}
	}
	if bizUser.LiveArea != "" {
		target.LiveAreaMap = map[string]struct{}{
			bizUser.LiveArea: {},
			md.GetLocationProvinceCode(bizUser.LiveArea): {},
		}
	}

	target.Gender = []int64{int64(bizUser.Gender)}
	target.Age = []int64{bizUser.Age}
	target.OS = []int64{bizCtx.PlatformType}
	target.Time = map[int64][]int64{l.getWeekDay(): {int64(time.Now().Hour())}}

	if len(bizUser.Crowds) > 0 {
		target.OrientationCrowd = make([]string, 0, len(bizUser.Crowds))
		target.ExcludeCrowd = make([]string, 0, len(bizUser.Crowds))
		for id := range bizUser.Crowds {
			target.OrientationCrowd = append(target.OrientationCrowd, id)
			target.ExcludeCrowd = append(target.ExcludeCrowd, id)
		}
	}

	target.ZoneIDs = []int64{bizCtx.ZoneID}

	target.ServingLevel = l.buildServingLevelQuery(bizCtx.ZoneID)

	return &target
}

func (l *AllRecallLogic) fillTargetItems(
	frameUser *model.FrameUser,
	cts []uint32,
	cpsv2 map[int64]*indexmodel.CPData,
	cache *recalldeliverdb.RecallDeliverCache,
) []*TargetItem {
	biz := zplusUser.ZplusUser3(frameUser)
	if biz.HistoryData == nil {
		biz.HistoryData = &zplusUser.HistoryData{}
	}

	items := make([]*TargetItem, 0, len(cts))
	targetCreatives := make(map[int64]int, len(cts))

	for _, cid := range cts {
		cpData, ok := cpsv2[int64(cid)]
		if !ok {
			continue
		}
		if cpData.IndexStatus == indexmodel.MsgTypeDel || cpData.Creative() == nil || cpData.Promotion() == nil {
			continue
		}
		ct := cpData.Creative()
		pt := cpData.Promotion()

		rd := cache.Get(ct.CreativeID)
		if rd == nil {
			continue
		}

		items = append(items, &TargetItem{
			UniqueID:                cpData.UniqueID,
			CreativeID:              ct.CreativeID,
			RecallLevel:             rd.RecallLevel,
			RecallDeliverRatio:      rd.RecallDeliverRatio,
			PreciseRankDeliverRatio: rd.PreciseRankDeliverRatio,
			Promotion:               pt,
			Creative:                ct,
		})
		targetCreatives[ct.CreativeID] = rd.RecallLevel
	}

	biz.HistoryData.TargetCreatives = targetCreatives
	return items
}

func (l *AllRecallLogic) truncateV2(items []*TargetItem, truncateNum int) []*TargetItem {
	res := make([]*TargetItem, 0, truncateNum)
	needSort := make([]*TargetItem, 0, len(items))

	for _, item := range items {
		if item.RecallLevel == md.RecallLevel1 && len(res) < truncateNum {
			res = append(res, item)
		} else {
			needSort = append(needSort, item)
		}
	}

	tNum := truncateNum - len(res) - recallLevel5TruncateNum
	if tNum <= 0 {
		return res
	}
	valid, filtered := l.truncateByPreciseRankDeliverRatio(needSort, tNum)
	res = append(res, valid...)
	res = append(res, l.truncateByRand(filtered, recallLevel5TruncateNum)...)
	return res
}

func (l *AllRecallLogic) truncateByPreciseRankDeliverRatio(items []*TargetItem, n int) (res, filtered []*TargetItem) {
	if len(items) <= n {
		return items, nil
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].PreciseRankDeliverRatio > items[j].PreciseRankDeliverRatio
	})
	return items[:n], items[n:]
}

func (l *AllRecallLogic) truncateByRand(items []*TargetItem, n int) []*TargetItem {
	if len(items) <= n {
		return items
	}
	result := make([]*TargetItem, n)
	for i := 0; i < n; i++ {
		j := i + rand.Intn(len(items)-i)
		items[i], items[j] = items[j], items[i]
		result[i] = items[i]
	}
	return result
}

func (l *AllRecallLogic) buildServingLevelQuery(zoneID int64) []md.ServingLevel {
	nowDate := time.Now().Format("2006-01-02")
	r := rand.Intn(10)
	sl := []md.ServingLevel{
		{Date: nowDate, Level: md.XgFqAll},
		{Date: nowDate, Level: md.XgFqMost},
	}
	if zoneID == topstoryZoneID {
		sl = append(sl, md.ServingLevel{Date: nowDate, Level: md.XgFqHalf})
		if r < 1 {
			sl = append(sl, md.ServingLevel{Date: nowDate, Level: md.XgFqLimit})
		}
	} else {
		if r < 8 {
			sl = append(sl, md.ServingLevel{Date: nowDate, Level: md.XgFqHalf})
		} else if r < 9 {
			sl = append(sl, md.ServingLevel{Date: nowDate, Level: md.XgFqLimit})
		}
	}
	return sl
}

func (l *AllRecallLogic) getWeekDay() int64 {
	switch time.Now().Weekday() {
	case time.Monday:
		return 1
	case time.Tuesday:
		return 2
	case time.Wednesday:
		return 3
	case time.Thursday:
		return 4
	case time.Friday:
		return 5
	case time.Saturday:
		return 6
	case time.Sunday:
		return 7
	}
	return 0
}
