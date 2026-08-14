package prefetch

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxcreativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/prefetchdb"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type PrefetchCache struct {
	prefetchKV    db.KV[prefetchdb.Key, []*adxItem.Creative]
	adxCreativeKV db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative]
}

func NewPrefetchCache(
	prefetchKV db.KV[prefetchdb.Key, []*adxItem.Creative],
	adxCreativeKV db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative],
) *PrefetchCache {
	return &PrefetchCache{
		prefetchKV:    prefetchKV,
		adxCreativeKV: adxCreativeKV,
	}
}

func (p *PrefetchCache) Get(ctx context.Context, requestCtx *model.FrameRequestContext, dspID int64) []*adxItem.Creative {
	key := prefetchdb.Key{DspID: dspID, ZoneID: requestCtx.GetBizContext().ZoneID}
	creatives, _ := p.prefetchKV.Get(ctx, key)
	if len(creatives) == 0 {
		return nil
	}
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	results := make([]*adxItem.Creative, 0, len(creatives))
	videoMap := map[int64]bool{}
	for _, creative := range creatives {
		result := p.getCreative(ctx, adxCtx.LaunchSetting, creative, dspID)
		if result.VideoID == nil {
			continue
		}
		if videoMap[typeconv.ToValue(result.VideoID)] {
			continue
		}
		results = append(results, result)
		videoMap[typeconv.ToValue(result.VideoID)] = true
	}
	return results
}

func (p *PrefetchCache) Set(creatives []*adxItem.Creative, zoneID, dspID int64, fullScreen bool) {
	for _, creative := range creatives {
		if creative.ThirdCreativeID == nil {
			continue
		}
		if creative.VideoData == nil && creative.VideoID == nil {
			continue
		}
		creative.FullScreen = fullScreen
		_ = p.prefetchKV.Set(context.Background(), prefetchdb.Key{DspID: dspID, ZoneID: zoneID}, []*adxItem.Creative{creative})
	}
}

func (p *PrefetchCache) getCreative(ctx context.Context, launchSetting *launch.LaunchSetting, cacheCreative *adxItem.Creative, dspID int64) *adxItem.Creative {
	auditCreative, _ := p.adxCreativeKV.Get(ctx, adxcreativedb.Key{DspID: dspID, CreativeID: cacheCreative.GetThirdCreativeID()})
	creative := &adxItem.Creative{}
	if auditCreative != nil && auditCreative.Asset != nil {
		creative.Brand = &adxItem.Brand{
			Name: auditCreative.Asset.GetBrand(),
			Logo: auditCreative.Asset.GetBrandLogo(),
		}
		launchGallerySize := p.getLaunchGallerySizeWrapper(auditCreative)

		if launchSetting != nil && len(launchGallerySize) > 0 {
			var image string
			if cacheCreative.FullScreen {
				image, _ = launch.SizeSelectString(launchGallerySize, launchSetting.Size)
			} else {
				image, _ = launch.SizeSelectString(launchGallerySize, launchSetting.HalfSize)
			}
			creative.Image = &image
			creative.ImageBottom = &image
		} else {
			creative.ImageBottom = auditCreative.Asset.ImageBottom
			creative.Image = auditCreative.Asset.Image
		}
		launchVideoSize := p.getLaunchVideoSizeWrapper(auditCreative)

		if launchSetting != nil && len(launchVideoSize) > 0 {
			var videoID int64
			if cacheCreative.FullScreen {
				videoID, _ = launch.SizeSelectInt64(launchVideoSize, launchSetting.Size)
			} else {
				videoID, _ = launch.SizeSelectInt64(launchVideoSize, launchSetting.HalfSize)
			}
			creative.VideoID = &videoID
		} else {
			creative.VideoID = auditCreative.Asset.VideoID
		}
		creative.GifImage = auditCreative.Asset.GifImage
		return creative
	}
	creative.Brand = cacheCreative.Brand
	creative.ImageBottom = cacheCreative.ImageBottom
	creative.Image = cacheCreative.Image
	creative.GifImage = cacheCreative.GifImage
	creative.VideoID = cacheCreative.VideoID
	return creative
}

func (p *PrefetchCache) getLaunchVideoSizeWrapper(auditCreative *adx_dsp_thrift.AdxCreative) []*launch.SizeWrapper {
	wrappers := make([]*launch.SizeWrapper, 0, len(auditCreative.Asset.LaunchVideo))
	for _, video := range auditCreative.Asset.LaunchVideo {
		wrapper := &launch.SizeWrapper{
			Value: video.GetVideoID(),
			Size: &launch.Size{
				Width:  video.GetWidth(),
				Height: video.GetHeight(),
			},
		}
		wrappers = append(wrappers, wrapper)
	}
	return wrappers
}

func (p *PrefetchCache) getLaunchGallerySizeWrapper(auditCreative *adx_dsp_thrift.AdxCreative) []*launch.SizeWrapper {
	wrappers := make([]*launch.SizeWrapper, 0, len(auditCreative.Asset.LaunchGallery))
	for _, image := range auditCreative.Asset.LaunchGallery {
		wrapper := &launch.SizeWrapper{
			Value: image.GetImage(),
			Size: &launch.Size{
				Width:  image.GetWidth(),
				Height: image.GetHeight(),
			},
		}
		wrappers = append(wrappers, wrapper)
	}
	return wrappers
}
