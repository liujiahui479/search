package grpc

import (
	"context"
	"fmt"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type PredictorGrpc struct {
	riskControlKV   db.KV[riskcontroldb.Key, any]
	inProcessServer predictor.PredictorServer
}

func NewPredictorGrpcInProcess(server predictor.PredictorServer, riskControlKV db.KV[riskcontroldb.Key, any]) *PredictorGrpc {
	return &PredictorGrpc{
		riskControlKV:   riskControlKV,
		inProcessServer: server,
	}
}

func (p *PredictorGrpc) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, timeout time.Duration) {

	if len(items) == 0 {
		return
	}
	requestID := requestCtx.GetCommonContext().RequestId()

	predictRequest := p.constructRequest(ctx, requestCtx, user, items)

	withValue := context.WithValue(ctx, model.ContextCtxKey, requestCtx.GetBizContext())
	withValue2 := context.WithValue(withValue, model.UserCtxKey, user.GetBizUser())

	var cID2ItemMap = make(model.ItemsMapValueType)
	for _, i := range items {
		cID2ItemMap[plutusModel.GetCreativeID(ctx, i)] = i.GetBizItem()
	}
	withValue3 := context.WithValue(withValue2, model.ItemsCtxKey, cID2ItemMap)

	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.predictor.zone.%d.adlen", requestCtx.GetBizContext().ZoneID), float64(len(predictRequest.Ads)))

	statsd.Increment(fmt.Sprintf("plutus-adserver-service.rank.zone.%d.predictor.request", requestCtx.GetBizContext().ZoneID))

	var (
		res *predictor.PredictResponse
		err error
	)

	ctxWithTimeout, cancel := context.WithTimeout(withValue3, timeout)
	defer cancel()

	done := make(chan struct{}, 1)
	go func() {
		res, err = p.inProcessServer.Predict(ctxWithTimeout, predictRequest)
		done <- struct{}{}
	}()
	select {
	case <-done:
	case <-ctxWithTimeout.Done():
		statsd.Increment(fmt.Sprintf("plutus-adserver-service.rank.zone.%d.predictor.timeout", requestCtx.GetBizContext().ZoneID))
		log.Errorf(ctx, "PredictorGrpc in-process predict timeout: %v , requestId=%v", ctxWithTimeout.Err(), requestID)
		return
	}

	if err != nil {
		statsd.Increment(fmt.Sprintf("plutus-adserver-service.rank.zone.%d.predictor.timeout", requestCtx.GetBizContext().ZoneID))
		log.Errorf(ctx, "PredictorGrpc predict fail: %v , requestId=%v", err, requestID)
		return
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).IsNewAderBoost = res.IsNewAderBoost
	p.toRankCreatives(requestCtx, ctx, items, res.Scores)
}
