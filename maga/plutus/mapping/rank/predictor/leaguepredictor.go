package predictor

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/quickappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/dream"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/modelpredictor"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/strategypredictor"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"

	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/db"
)

const (
	predictMethodModel    = "model"
	predictMethodStrategy = "strategy"
	predictMethodLeague   = "league"
)

type LeaguePredictorLogic struct {
	*mapping.Paginator

	ModelClient   serving.PredictServiceClient                  `option:"model_client"`
	ModelName     string                                        `option:"model_name"`
	PredictType   int32                                         `option:"predict_type"`
	FieldTargets  []string                                      `option:"fieldTarget"`
	BusinessSign  string                                        `inject:"business_sign"`
	PredictMethod string                                        `inject:"predict_method"`
	QACVRDB       db.KV[quickappdb.CVRKey, *quickappdb.CVRData] `inject:"quick_app_cvr_db"`
	Ray           *tokendb.MysqlKV                              `inject:"tokenKV"`
	NewContext    int                                           `option:"new_context"`
	Dimension     string                                        `option:"dimension"`

	modelPredictor          *modelpredictor.ModelPredictor
	strategyPredictor       *strategypredictor.StrategyPredictor
	leagueStrategyPredictor *dream.DreamPredictor
	defaultConfig           *strategypredictor.Config
}

func (p *LeaguePredictorLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)

	if err := apollo.Monitoring("application", "quick_predictor_config", apollo.ParseAsJSON[strategypredictor.Config], &p.defaultConfig); err != nil {
		return nil, err
	}

	p.modelPredictor = modelpredictor.NewModelPredictor(p.ModelClient, p.ModelName, serving.PredictType(p.PredictType), p.Dimension)
	p.strategyPredictor = strategypredictor.NewStrategyPredictor(p.QACVRDB, p.Ray, p.defaultConfig)

	leagueStrategyPredictor, err := dream.NewDreamPredictor(p.Ray, p.QACVRDB, p.FieldTargets)
	if err != nil {
		return nil, err
	}
	p.leagueStrategyPredictor = leagueStrategyPredictor

	p.Func = p.do
	return p, nil
}

func (p *LeaguePredictorLogic) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	qaItems := p.selectItems(items)
	if len(qaItems) == 0 {
		return items, nil
	}

	if p.NewContext == 1 {
		ctx = context.Background()
	}

	switch p.PredictMethod {
	case predictMethodModel:
		p.modelPredictor.Predict(ctx, requestCtx, user, qaItems, p.FieldTargets, p.BusinessSign)
	case predictMethodLeague:
		p.leagueStrategyPredictor.Do(ctx, requestCtx, qaItems)
	default:
		p.strategyPredictor.Predict(ctx, requestCtx, user, qaItems, p.FieldTargets)
	}

	return items, nil
}

func (p *LeaguePredictorLogic) selectItems(items []*model.FrameItem) []*model.FrameItem {
	qaItems := make([]*model.FrameItem, 0, len(items))
	if p.BusinessSign == "quickapp_all" {
		for _, item := range items {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			if pandoraItem.BusinessSign == "quickapp" || pandoraItem.BusinessSign == "quickapp_cold" {
				qaItems = append(qaItems, item)
			}
		}
	} else {
		for _, item := range items {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			if pandoraItem.BusinessSign == p.BusinessSign {
				qaItems = append(qaItems, item)
			}
		}
	}
	return qaItems
}
