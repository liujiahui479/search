package rpc

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/thrift-go/ad_ctr_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type CtrRPC struct {
	ctr2Client ad_ctr_thrift.AdCtrService

	riskControlKV db.KV[riskcontroldb.Key, any]
	timeout       time.Duration
}

func NewCtrRPC(ctr2Client ad_ctr_thrift.AdCtrService, riskControlKV db.KV[riskcontroldb.Key, any], timeout time.Duration) *CtrRPC {
	res := &CtrRPC{
		ctr2Client:    ctr2Client,
		riskControlKV: riskControlKV,
		timeout:       timeout,
	}
	return res
}

func (p *CtrRPC) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {

	ads := p.constructAdInfos(ctx, requestCtx, user, items)
	if len(ads) == 0 {
		return
	}
	ctrUser := p.constructUser(ctx, requestCtx, user)
	ctrCtx := p.constructContext(ctx, requestCtx, user)
	token := p.constructToken()

	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.ctr.zone.%d.adlen", requestCtx.GetBizContext().ZoneID), float64(len(ads)))

	ctxWithTimout, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	//nolint:contextcheck
	res, err := p.ctr2Client.GetPerformanceScores(ctxWithTimout, ctrUser, ads, ctrCtx, token, requestCtx.GetBizContext().PVID, false)
	if err != nil {
		log.Errorf(ctx, "[DEBUG] CtrRPC GetPerformanceScores err:%v", err)
		return
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).IsNewAderBoost = res.IsNewAderBoost
	p.toRankCreatives(ctx, items, res.Scores)
}
