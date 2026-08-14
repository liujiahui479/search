package fetch

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const N = 7

type RetentionInstall struct {
	Redis redis.Client `inject:"redis"`
}

func (ri *RetentionInstall) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK {
		return nil
	}

	if user.GetBizUser().DeviceInfo == nil {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
		return nil
	}

	if user.GetBizUser().DeviceInfo.OAID != "" && len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
		return nil
	}

	var err error
	if user.GetBizUser().DeviceInfo.OAID != "" {
		err = ri.getFromRedis(ctx, requestCtx, user.GetBizUser().DeviceInfo.OAID)
	}
	if len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		err = ri.getFromRedis(ctx, requestCtx, user.GetBizUser().DeviceInfo.CAIDs[0].String())
	}

	if err != nil {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
	}

	return nil
}

func (ri *RetentionInstall) getFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, id string) error {
	bizCtx := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)

	pipe := ri.Redis.Pipeline()
	install1 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:install:%s", bizCtx.Timestamp.AddDate(0, 0, -1).Format("20060102"), id))
	install3 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:install:%s", bizCtx.Timestamp.AddDate(0, 0, -2).Format("20060102"), id))
	install7 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:install:%s", bizCtx.Timestamp.AddDate(0, 0, -6).Format("20060102"), id))
	launch1 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:launch:%s", bizCtx.Timestamp.AddDate(0, 0, -1).Format("20060102"), id))
	launch3 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:launch:%s", bizCtx.Timestamp.AddDate(0, 0, -2).Format("20060102"), id))
	launch7 := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-no-cpa-set:%s:launch:%s", bizCtx.Timestamp.AddDate(0, 0, -6).Format("20060102"), id))
	rstNext := pipe.SMembers(ctx, fmt.Sprintf("ad-effect:product-retain-set:%s:next_retain:%s", bizCtx.Timestamp.Format("20060102"), id))

	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Errorf(ctx, "retention install get from redis error: %s", err.Error())
		return err
	}

	pandoraCtx.RetentionData.Install1 = install1.Val()
	pandoraCtx.RetentionData.Install3 = install3.Val()
	pandoraCtx.RetentionData.Install7 = install7.Val()
	pandoraCtx.RetentionData.Launch1 = launch1.Val()
	pandoraCtx.RetentionData.Launch3 = launch3.Val()
	pandoraCtx.RetentionData.Launch7 = launch7.Val()
	pandoraCtx.RetentionData.NextRetain = rstNext.Val()
	return nil
}
