package predictor

import (
	"context"
	"fmt"
	"time"

	"github.com/chenyanchen/db"

	inprocesspredictor "git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/grpc"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

// @TYPE: feature
type PredictorLogic struct {
	*mapping.Paginator

	RiskControlKV       db.KV[riskcontroldb.Key, any] `inject:"riskControlKV"`
	plutusPredictorGrpc *grpc.PredictorGrpc
}

func (p *PredictorLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)

	server, err := inprocesspredictor.Init()
	if err != nil {
		return nil, fmt.Errorf("init in-process predictor: %w", err)
	}
	p.plutusPredictorGrpc = grpc.NewPredictorGrpcInProcess(server, p.RiskControlKV)

	p.Func = p.do
	return p, nil
}

func (p *PredictorLogic) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	zoneID := requestCtx.GetBizContext().ZoneID
	normalItems := p.selectItems(items)
	timeout := p.getTimeoutByZone(zoneID)

	if len(normalItems) == 0 {
		return items, nil
	}

	now := time.Now()
	p.plutusPredictorGrpc.Do(ctx, requestCtx, user, normalItems, timeout)
	if zoneID == modelZone.AdZoneZhiMengFeed {

		statsd.Timing(fmt.Sprintf(predictorZone10005Time, zae.Service(), int64(requestCtx.GetBizContext().ChannelID)), time.Since(now))
	}

	statsd.Timing(fmt.Sprintf(predictorZoneTime, zae.Service(), zoneID), time.Since(now))
	return items, nil
}

func (p *PredictorLogic) selectItems(items []*model.FrameItem) []*model.FrameItem {
	bidItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if pandoraItem.BusinessSign == "" {
			bidItems = append(bidItems, item)
		}
	}
	return bidItems
}

func (p *PredictorLogic) getTimeoutByZone(zoneID int64) time.Duration {
	selectTimeout := 80
	switch zoneID {
	case modelZone.AdZoneAppFeed:
		selectTimeout = 280
	case modelZone.AdZoneShortContainerAnswer, modelZone.AdZoneShortContainerArticle, modelZone.AdZoneAppSearchPage:
		selectTimeout = 200
	case modelZone.AdZoneAppAnswerNewBig, modelZone.AdZoneAppQuestionFeed:
		selectTimeout = 240
	case modelZone.AdZoneArticleBottom:
		selectTimeout = 250
	case modelZone.AdZoneMobileQABottom, modelZone.AdZoneMobileQaAcross, modelZone.AdZoneMobileAnswerLeaderBoard2:
		selectTimeout = 250
	case modelZone.AdZoneZhiMengFeed:
		selectTimeout = 170
	case modelZone.AdZoneHotSearch:
		selectTimeout = 100
	case modelZone.AdZoneMAU, modelZone.AdZoneNuwa:
		selectTimeout = 200
	case modelZone.AdZoneAppRewardSelfWelfare:
		selectTimeout = 400
	}
	return time.Duration(selectTimeout) * time.Millisecond
}
