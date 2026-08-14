package queryrewrite

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"
	"strconv"
	"strings"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"

	"github.com/chenyanchen/db"
)

// @TYPE: recall
type QueryRewriteRecallLogic struct {
	*recall.Logger
	RecallType     zplusItem.RecallType
	RecallTypeInt  int                               `inject:"recallType"`
	Index          redis.Client                      `inject:"indexRedis"`
	Rewrite        redis.Client                      `inject:"rewriteRedis"`
	BlackQueryList []string                          `inject:"QueryBlacklist"`
	LabApolloKey   string                            `option:"LabApolloKey"`
	LabKV          db.KV[string, *client.ZlabClient] `option:"labKV"`
	RecallNum      int                               `option:"RecallNum"`
	blackQuery     map[string]struct{}
	recallNumLabKV db.KV[zplusUser.AbID, int]
}

func New(name string, config map[string]string, index redis.Client, rewrite redis.Client, recallType int, blackQuery map[string]struct{}, recallNumLabKV db.KV[zplusUser.AbID, int]) *QueryRewriteRecallLogic {
	res := &QueryRewriteRecallLogic{
		Logger:         recall.NewLogger(name, config),
		blackQuery:     blackQuery,
		Index:          index,
		Rewrite:        rewrite,
		RecallType:     zplusItem.RecallType(recallType),
		recallNumLabKV: recallNumLabKV,
	}
	res.LogFunc = res.realRecall
	return res
}

func (r *QueryRewriteRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.realRecall
	r.RecallType = zplusItem.RecallType(r.RecallTypeInt)
	r.blackQuery = make(map[string]struct{}, len(r.BlackQueryList))
	for _, query := range r.BlackQueryList {
		r.blackQuery[query] = struct{}{}
	}

	if r.LabApolloKey != "" {
		r.recallNumLabKV = genericdb.NewAbParamKV[int](r.LabApolloKey, r.LabKV)
	} else {
		r.recallNumLabKV = genericdb.NewMockAbParamKV[int](r.RecallNum)
	}
	return r, nil
}

func (r *QueryRewriteRecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	query := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.Query

	var items []*model.FrameItem

	if _, ok := r.blackQuery[query]; ok {
		return items, nil
	}

	res := r.searchIndex(ctx, query)
	buildItems := r.buildItems(requestCtx, res)

	recallNum, err := r.recallNumLabKV.Get(ctx, zplusUser.ZplusUser2(user.GetBizUser().Pandora).AbID)
	if err != nil {
		log.Errorf(ctx, "get recallNum from lab error: %s, recallType:%d", err.Error(), r.RecallType)
	}
	if recallNum > 0 && len(buildItems) > recallNum {
		buildItems = buildItems[:recallNum]
	}

	return buildItems, nil
}

func (r *QueryRewriteRecallLogic) buildItems(requestCtx *model.FrameRequestContext, contents []interface{}) []*model.FrameItem {
	items := make([]*model.FrameItem, 0, len(contents))
	mContents := make(map[model.FrameUniqueID]struct{}, len(contents))

	for _, item := range contents {
		contentUnitListStr, _ := item.(string)
		contentUnitList := strings.Split(contentUnitListStr, ",")
		for _, contentUtilStr := range contentUnitList {
			splits := strings.Split(contentUtilStr, "#")
			if len(splits) != splitNum {
				continue
			}
			contentID, err := strconv.ParseInt(splits[0], 10, 64)
			if err != nil {
				return nil
			}
			contentType := splits[1]
			zagItem := model.NewFrameItemData(requestCtx)
			id := model.FrameUniqueID{
				Id:      contentID,
				DocType: ParseContentType(contentType),
			}

			if _, ok := mContents[id]; ok {
				continue
			}

			temp := &zplusItem.Item{
				DocID: id,
				Recall: &zplusItem.RecallSet{
					Types: []zplusItem.RecallType{r.RecallType},
				},
			}

			zagItem.SetBizItem(&modelItem.Item{
				Pandora: temp,
			})

			commonItem := zagItem.GetCommonItem()
			commonItem.SetRecallIndex(int(r.RecallType))
			commonItem.SetRecallGroup(r.RecallType.String())
			commonItem.SetId(&content.DocIdentity{
				DocType: id.DocType,
				Id:      id.Id,
			})
			items = append(items, zagItem)
			mContents[id] = struct{}{}
		}
	}
	return items
}

func (r *QueryRewriteRecallLogic) searchIndex(ctx context.Context, query string) []interface{} {
	res, err := r.Rewrite.Get(ctx, query).Result()
	if err != nil {
		return []interface{}{}
	}

	themeList := strings.Split(res, ",")
	if len(themeList) == 0 {
		log.Warnf(ctx, "themelist is empty")
		return []interface{}{}
	}

	if len(themeList) == 0 {
		return []interface{}{}
	}

	result, err := r.Index.MGet(ctx, themeList...).Result()
	if err != nil || len(result) == 0 {
		log.Warnf(ctx, "theme item get fail")
	}
	return result
}

func ParseContentType(ori string) content.DocType_Type {
	switch strings.ToLower(ori) {
	case "post":
		return content.DocType_Article
	case "answer":
		return content.DocType_Answer
	case "zvideo":
		return content.DocType_Video
	case "pin":
		return content.DocType_Pin
	}
	return content.DocType_Unknown
}

const (
	ApolloQueryRewriteRecallBlackQuery = "query_rewrite_recall_black_query"
	StatsdRelFilterBlackList           = "zplus_engine.rel_filter_black_list.%s.count"
	StatsdRecallBlackQuery             = "zplus_engine.recall_balck_query.%s"
)

const splitNum = 2
