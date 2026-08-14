package multiobjective

import (
	"context"
	"math"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/mopdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MopConfig struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
	A float64 `json:"a"`
	P int64   `json:"p"`
}

type MORelevance struct {
	*mapping.Paginator
	moConfigKV             db.KV[string, MopConfig]
	GlobalRelevanceScoreKV db.KV[string, mopdb.GlobalRelevanceScore] `inject:"multiobjectiveKV"`
}

func NewMORelevance(
	name string,
	config map[string]string,
	kv db.KV[string, mopdb.GlobalRelevanceScore],
	moConfigKV db.KV[string, MopConfig],
) *MORelevance {
	l := &MORelevance{
		Paginator:              mapping.NewPaginator(name, config),
		GlobalRelevanceScoreKV: kv,
		moConfigKV:             moConfigKV,
	}
	l.Func = l.process
	return l
}

func (f *MORelevance) InitLogic(name string, config map[string]string) (any, error) {
	f.Paginator = mapping.NewPaginator(name, config)
	f.Func = f.process

	var err error
	f.moConfigKV, err = genericdb.NewApolloKV("application", genericdb.ParseAsJSON[MopConfig])
	if err != nil {
		return nil, err
	}

	return f, nil
}

func (f *MORelevance) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	cfg, err := f.moConfigKV.Get(ctx, "multi_objective_relevance")
	if err != nil {
		log.Warnf(ctx, "[MOP Config] err: %+v", err)
		return items, nil
	}

	score, err := f.GlobalRelevanceScoreKV.Get(ctx, key())
	if err != nil {
		log.Warnf(ctx, "[MOP GlobalRelevanceScoreKV] err: %+v", err)
		return items, nil
	}

	globalRel := score.Avg
	idx := int(cfg.P/5 - 1)
	if idx < len(score.Quantile) && idx >= 0 {
		globalRel = score.Quantile[idx]
	}

	if globalRel <= 0 {
		log.Warnf(ctx, "[MOP GlobalRelevanceScoreKV] invalid globalRel: %f", globalRel)
		return items, nil
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.Title == nil || bizItem.Title.Relation == nil {
			continue
		}

		bizItem.GetRanking().MOScore = cfg.A * math.Min(cfg.Z, math.Pow(math.Max(cfg.X, bizItem.Title.Relation.RelationScore/globalRel-1), cfg.Y))
		statsd.TimeInMilliseconds("zplus_engine.multi_objective.relevance.score", bizItem.GetRanking().MOScore)
	}
	return items, nil
}

func key() string {
	return "zplus-mt-global-rel:10001:" + time.Now().Format("20060102")
}
