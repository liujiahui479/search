package glorypdb

import (
	"context"
	"fmt"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"strconv"
)

type DarkAssetReplace struct {
	*model.FrameFilterLogic
}

func (r *DarkAssetReplace) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameFilterLogic = model.NewFrameFilterLogic(name, config)
	r.FilterFunc = r.ReplaceAsset
	return r, nil
}

const (
	statsdMatch    = "adx.pdb_dark.adid.%v.asset.match.creative.%v"
	statsdGeneral  = "adx.pdb_dark.adid.%v.asset.general.creative.%v"
	statsdThirdErr = "adx.pdb_dark.adid.%v.err.reason.%v"
)

const defaultAdverb = "default"

func (r *DarkAssetReplace) ReplaceAsset(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	resItems := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.IsDarkAsset {
			continue
		}
		if adxIt.PDBThird != nil && adxIt.PDBThird.DarkZone > 0 {
			continue
		}
		resItems = append(resItems, item)
	}

	for _, item := range items {
		thirdAdxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if thirdAdxIt.PDBThird != nil && thirdAdxIt.PDBThird.DarkZone > 0 {
			if thirdAdxIt.GetNewAdV2() == nil || len(thirdAdxIt.GetNewAdV2().Creatives) == 0 {
				statsd.Increment(fmt.Sprintf(statsdThirdErr, thirdAdxIt.ID, thirdAdxIt.Reason))
				continue
			}

			assetAD := r.findAdByID(thirdAdxIt.PDBThird.AdID, items)
			if assetAD == nil {
				log.Errorf(context.Background(), "adid:%d asset ad not found", thirdAdxIt.PDBThird.AdID)
				continue
			}

			var match = false
			var generalAssetCreative *ad_v2.Creative
			for _, assetCreative := range assetAD.Creatives {

				if assetCreative.GetIsGeneralDarkCreative() {
					generalAssetCreative = assetCreative
				}

				if r.generateAssetMd5(thirdAdxIt.Creatives[0]) == assetCreative.GetDarkAssetKey() {
					r.replaceAsset(thirdAdxIt.GetNewAdV2().Creatives[0], assetCreative)
					r.replaceADInfo(thirdAdxIt.GetNewAdV2(), assetAD)
					thirdAdxIt.AdVerb = defaultAdverb
					statsd.Increment(fmt.Sprintf(statsdMatch, thirdAdxIt.ID, assetCreative.GetID()))
					match = true
				}
			}

			if !match && generalAssetCreative != nil {
				r.replaceAsset(thirdAdxIt.GetNewAdV2().Creatives[0], generalAssetCreative)
				r.replaceADInfo(thirdAdxIt.GetNewAdV2(), assetAD)
				thirdAdxIt.AdVerb = defaultAdverb
				statsd.Increment(fmt.Sprintf(statsdGeneral, thirdAdxIt.ID, generalAssetCreative.GetID()))
			}

			if !match && generalAssetCreative == nil {
				log.Errorf(ctx, "adID %v dark asset not match and general asset not found", thirdAdxIt.PDBThird.AdID)
				continue
			}

			resItems = append(resItems, item)
		}
	}

	return resItems, nil
}

func (r *DarkAssetReplace) findAdByID(adID int64, candidates []*model.FrameItem) *ad_v2.AdV2 {
	for _, candidate := range candidates {
		adxIt := adxItem.AdxItem(candidate.GetBizItem().Pandora)
		if !adxIt.IsDarkAsset {
			continue
		}
		if adxIt.NewAd == nil || len(adxIt.NewAd.AdsV2) == 0 {
			log.Errorf(context.Background(), "adid:%d newAd list empty", adID)
			return nil
		}
		if adxIt.NewAd.AdsV2[0].ID == adID && adxIt.NewAd.AdsV2[0].GetOpenDark() {
			return adxIt.NewAd.AdsV2[0]
		}
	}
	return nil
}

func (r *DarkAssetReplace) replaceAsset(originalCreative, targetCreative *ad_v2.Creative) {
	originalCreative.Style = targetCreative.Style
	originalCreative.Asset.Imgs = targetCreative.Asset.Imgs
	originalCreative.Asset.BrandLogo = targetCreative.Asset.BrandLogo
	originalCreative.Asset.BrandName = targetCreative.Asset.BrandName
	originalCreative.Asset.Title = targetCreative.Asset.Title
	originalCreative.Asset.Desc = targetCreative.Asset.Desc
	originalCreative.Asset.ImageRatioExtra = targetCreative.Asset.ImageRatioExtra
}

func (r *DarkAssetReplace) replaceADInfo(originalAd, targetAd *ad_v2.AdV2) {
	originalAd.Expand.DisplayAdvertisingTag = targetAd.Expand.DisplayAdvertisingTag
	originalAd.Style = targetAd.Style
}

func (r *DarkAssetReplace) generateAssetMd5(creative *adxItem.Creative) string {
	var cid *string
	switch {
	case creative.VideoData != nil && creative.VideoData.URL != nil:
		cid = creative.VideoData.URL
	case creative.VideoID != nil:
		videoStr := strconv.FormatInt(*creative.VideoID, 10)
		cid = &videoStr
	case creative.Image != nil:
		cid = creative.Image
	case creative.ImageBottom != nil:
		cid = creative.ImageBottom
	case len(creative.Gallery) > 0:
		cid = &creative.Gallery[0].URL
	case creative.Title != nil:
		cid = creative.Title
	}
	if cid != nil && *cid != "" {
		return crypto.MD5([]byte(*cid))
	}
	return ""
}
