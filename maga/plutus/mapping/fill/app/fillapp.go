package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/androidappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/iosappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
)

const (
	minDownloadNum  = 100
	minScoreAndroid = 3.5
	minScoreIOS     = 3.0
)

const mBytes float64 = 1048576.0

type FillAppLogic struct {
	*mapping.Paginator

	AndroidAppKV db.KV[string, *androidappdb.AndroidAppInfo] `inject:"androidAppKV"`
	IOSAppKV     db.KV[string, *iosappdb.IOSAppInfo]         `inject:"iOSAppKV"`
}

func (p *FillAppLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.fill
	return p, nil
}

func (p *FillAppLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		switch plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() {
		case creativedb.TargetTypeAndroid:
			plutusItem.PlutusItem(item.GetBizItem().Pandora).AndroidAppInfo = p.getAndroidAppInfo(ctx, item)
		case creativedb.TargetTypeIOS:
			plutusItem.PlutusItem(item.GetBizItem().Pandora).IOSAppInfo = p.getIOSAppInfo(ctx, item)
		}
	}
	return items, nil
}

func (p *FillAppLogic) getAndroidAppInfo(ctx context.Context, item *model.FrameItem) *androidappdb.AndroidAppInfo {

	appInfo := p.getAppInfo(ctx, item)
	if appInfo == nil {
		appInfo = &androidappdb.AndroidAppInfo{}
	}

	if appInfo.DownloadNum != nil && *appInfo.DownloadNum != "" {
		if num, _ := strconv.ParseInt(*appInfo.DownloadNum, 10, 64); num < minDownloadNum {
			appInfo.DownloadNum = nil
		}
	}
	if appInfo.Score != nil && *appInfo.Score < minScoreAndroid {
		appInfo.Score = nil
	}
	appInfo.ApkSize = p.constructApkSize(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.ApkSize)
	return appInfo
}

func (p *FillAppLogic) constructApkSize(apkSize int64) *float64 {
	if apkSize <= 0 {
		return nil
	}

	value, _ := strconv.ParseFloat(fmt.Sprintf("%.1f", float64(float64(apkSize)/mBytes)), 64)
	return &value
}

func (p *FillAppLogic) getIOSAppInfo(ctx context.Context, item *model.FrameItem) *iosappdb.IOSAppInfo {
	bundleID := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.BundleID
	if bundleID == "" {
		return nil
	}
	appInfo, err := p.IOSAppKV.Get(ctx, bundleID)
	if appInfo == nil || err != nil {
		log.Errorf(ctx, "[FillAppLogic] bundleID: %s getIOSAppInfo fail error:%v", bundleID, err)
		return nil
	}

	if appInfo.Score == nil || *appInfo.Score <= minScoreIOS {
		return nil
	}

	return appInfo
}

func (p *FillAppLogic) getAppInfo(ctx context.Context, item *model.FrameItem) *androidappdb.AndroidAppInfo {
	creativeInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo
	if creativeInfo == nil {
		return nil
	}
	if creativeInfo.APPInfoStruct != nil {
		appInfo := creativeInfo.APPInfoStruct
		result := &androidappdb.AndroidAppInfo{
			AppName:           &appInfo.Name,
			AppVersion:        &appInfo.AppVersion,
			Developer:         &appInfo.Developer,
			Description:       &appInfo.DescriptionURL,
			AppPrivacyURL:     &appInfo.AppPrivacyURL,
			AppPermissionsURL: &appInfo.AppPermissionsURL,
		}
		if appInfo.Score > 0 {
			result.Score = &appInfo.Score
		}
		if appInfo.DownloadNum > 0 {
			downloadNum := strconv.FormatInt(appInfo.DownloadNum, 10)
			result.DownloadNum = &downloadNum
		}
		return result
	}
	apkName := creativeInfo.ApkName
	if apkName == "" {
		return nil
	}

	statsd.Increment(fmt.Sprintf("plutus-adserver-tower.apk_name.get_app_info.%s.count", strings.ReplaceAll(apkName, ".", "_")))

	appInfo, err := p.AndroidAppKV.Get(ctx, apkName)
	if err != nil || appInfo == nil {
		log.Errorf(ctx, "[FillAppLogic] apkName: %s getAndroidAppInfo fail error:%v", apkName, err)
		statsd.Increment("plutus-adserver-tower.apk_name.empty")
	}
	return appInfo
}
