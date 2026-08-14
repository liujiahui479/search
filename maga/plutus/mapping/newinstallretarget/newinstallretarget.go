package newinstallretarget

import (
	"context"
	"fmt"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const newinstallBucket = "plutus-adserver-service.newinstall.uuid.%d.%s.count"

// @TYPE: mapping
type NewInstallRetargetMark struct {
	XGConfig   *xgconfig.XGConfig  `inject:"xg_config"`
	UserDataKV *userdatadb.RedisKV `inject:"userDataKV"`
}

func (n *NewInstallRetargetMark) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK {
		return nil
	}
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil
	}

	pandoraContext := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	packageNameList := pandoraContext.NewInstallRetargetData.PackageNameList
	if len(packageNameList) == 0 {
		return nil
	}

	if pandoraContext.NewInstallRetargetData.Click >= 10 {
		return nil
	}

	newInstallRetargetConfig := n.XGConfig.NewInstallRetargetConfig()
	if len(newInstallRetargetConfig) == 0 {
		return nil
	}

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		cfg := newInstallRetargetConfig[pandoraItem.IndexAd.GetProductUUID()]
		if cfg == nil {
			continue
		}

		if pandoraItem.IndexAd.GetConversionPrice() == 0 {
			statsd.Increment(fmt.Sprintf(newinstallBucket, pandoraItem.IndexAd.GetProductUUID(), "conversion_price"))
			continue
		}

		packageName := pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
		if packageName == "" {
			statsd.Increment(fmt.Sprintf(newinstallBucket, pandoraItem.IndexAd.GetProductUUID(), "no_package_name"))
			continue
		}
		if !slices.Contains(packageNameList, packageName) {
			statsd.Increment(fmt.Sprintf(newinstallBucket, pandoraItem.IndexAd.GetProductUUID(), "package_not_in"))
			continue
		}

		userData := n.UserDataKV.GetByID(ctx, item.GetBizItem().UserID, "install")
		if userData == nil || userData.Install*pandoraItem.IndexAd.GetConversionPrice() < userData.Cost {
			statsd.Increment(fmt.Sprintf(newinstallBucket, pandoraItem.IndexAd.GetProductUUID(), "cpa"))
			continue
		}

		statsd.Increment(fmt.Sprintf(newinstallBucket, pandoraItem.IndexAd.GetProductUUID(), "success"))
		pandoraItem.NewInstallRetarget.Mark = true
		pandoraItem.NewInstallRetarget.Config = cfg
		pandoraContext.RankMark = true
	}

	return nil
}
