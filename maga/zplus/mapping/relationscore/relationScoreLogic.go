package relationscore

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/relationscoredb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/logger"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	api "git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"github.com/chenyanchen/db"
)

type RelationScoreLogic struct {
	*mapping.Paginator
	RelationScoreKV   db.BatchKV[relationscoredb.Key, *zplusItem.Relation] `inject:"relationScoreKV"`
	RelationScoreKVV6 db.BatchKV[relationscoredb.Key, *zplusItem.Relation] `inject:"relationScoreKVV6"`
}

func NewRelationScoreLogic(name string, config map[string]string, relationscorekv db.BatchKV[relationscoredb.Key, *zplusItem.Relation]) *RelationScoreLogic {
	res := &RelationScoreLogic{
		Paginator:       mapping.NewPaginator(name, config),
		RelationScoreKV: relationscorekv,
	}
	res.Func = res.fetch
	return res
}

func (r *RelationScoreLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.fetch
	return r, nil
}

func (r *RelationScoreLogic) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetCommonContext().AbMap()["ve_a_relation"] == "1" ||
		requestCtx.GetCommonContext().AbMap()["ve_a_relation"] == "2" {

		return items, nil
	}

	startTime := time.Now()
	defer func() {
		statsd.Timing(statsdRelationScoreTime, time.Since(startTime))
	}()
	titleNum := 0
	for _, item := range items {
		titleNum += len(zplusItem.ZplusItem2(item.GetBizItem().Pandora).Titles)
	}

	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	queryInfo := bizContext.Features.QueryInfo

	titles := make(map[string]*zplusItem.Title, titleNum)
	keys := make([]relationscoredb.Key, 0, titleNum)

	useV6 := r.useV6(requestCtx)

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		snippet := zplusItem.ZplusItem3(item).DynamicAbstract
		for _, title := range bizItem.Titles {
			titles[title.ID] = title
			key := relationscoredb.Key{
				Query:   queryInfo.Query,
				TitleID: title.ID,
				CacheID: title.CacheID,
				Title:   title.Title,
			}
			if useV6 {
				key.Snippet = snippet
			}
			keys = append(keys, key)
		}
	}

	relationScoreCtx := &relationscoredb.Context{

		ZaRequestID:  requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID],
		Query:        bizContext.Features.QueryInfo.Query,
		QueryProfile: bizContext.Features.QueryInfo.QueryProfile,
		MemberID:     user.MemberId(),
		Platform:     api.Platform(requestCtx.GetBizContext().PlatformType),
		Titles:       titles,
	}

	kv := r.RelationScoreKV
	if useV6 {
		kv = r.RelationScoreKVV6
	}

	res, err := kv.Get(relationscoredb.NewContext(ctx, relationScoreCtx), keys)
	if err != nil {
		log.Errorf(ctx, "get relation score: %v", err)
	}

	statsd.TimeInMilliseconds("zplus_engine.relation_score_logic.title.number", float64(titleNum))
	statsd.Gauge(fmt.Sprintf("zplus_engine.rank_relation_score_logic.title.%s.number", "1"), float64(titleNum))

	exp := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_index"]
	relations := collectRelation(res, exp)

	kafkaDataList := make([]map[string]interface{}, 0, len(items)*10)

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		for _, title := range bizItem.Titles {
			relation, ok := relations[title.ID]
			if exp == "3" {
				relation, ok = relations[title.CacheID]
			}

			if !ok {
				continue
			}
			title.Relation = relation
			kafkaDataList = append(kafkaDataList, logger.BuildKafkaData(bizContext, bizItem, title))
		}
	}
	bizContext.Internal.RankRelevanceScoreData = kafkaDataList

	diffStat(titles)

	return items, nil
}

func diffStat(titles map[string]*zplusItem.Title) {
	const prefix = "zplus_engine.fill_resp.stat"
	const sep = "."
	var base float64 = 1000000
	correctCnt := 0
	dynamicFsErrCnt := 0
	predictErrCnt := 0
	relatScoreZeroCnt := 0
	relatScoreMinusCnt := 0
	for _, doc := range titles {
		statsd.Increment(strings.Join([]string{prefix, "relation_score_rel_count"}, sep))
		statsd.TimeInMilliseconds(strings.Join([]string{prefix, "relation_score_rel"}, sep), doc.Relation.RelationScore*base)
		if doc.IsDynamic == 1 && (len(doc.BertEmbedding) == 0 || len(doc.Segment) == 0) {

			dynamicFsErrCnt += 1
		}
		if doc.Relation.RelPredicted {
			correctCnt += 1
		} else {
			predictErrCnt += 1
		}
		if doc.Relation.RelationScore == 0 {
			relatScoreZeroCnt += 1
		}
		if doc.Relation.RelationScore < 0 {
			relatScoreMinusCnt += 1
		}
	}

	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "correctCnt"}, sep), float64(correctCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "dynamicFsErrCnt"}, sep), float64(dynamicFsErrCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "predictErrCnt"}, sep), float64(predictErrCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "relatScoreZeroCnt"}, sep), float64(relatScoreZeroCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "relatScoreMinusCnt"}, sep), float64(relatScoreMinusCnt))
}

func (r *RelationScoreLogic) useV6(requestCtx *model.FrameRequestContext) bool {
	exp := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_zhi_rel"]
	return exp == "1" || exp == "2" || exp == "3"
}

func collectRelation(relations map[relationscoredb.Key]*zplusItem.Relation, exp string) map[string]*zplusItem.Relation {
	res := make(map[string]*zplusItem.Relation, len(relations))
	for key, relation := range relations {
		if exp == "3" {
			res[key.CacheID] = relation
		} else {
			res[key.TitleID] = relation
		}

	}
	return res
}
