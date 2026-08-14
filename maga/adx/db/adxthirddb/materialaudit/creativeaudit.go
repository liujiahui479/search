package materialaudit

import (
	"context"
	"slices"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxcreativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	auditStatusPassed  = 1
	auditStatusRefused = 2
)

var dynamicLandingURLDealIDs = []int64{
	22060610000001, 22060610000002, 22060610000003, 22060610000004, 22080110000004, 22080110000005, 22080110000006, 22080110000007, 22092310000006, 22092310000007, 22092310000008, 22092310000009, 22110210000002, 22110210000003, 22121610000006, 22121610000007, 22123010000023, 22123010000024, 23030210000017, 23030210000018, 23041110000006, 23041110000008, 23041110000009, 23041110000010, 23051710000004, 23051710000005, 24972355468164, 24990028127940, 24995568840324, 25084071336200, 25084073555908, 25084077061384, 24990019991300, 25084075357700, 25126807929476, 25126826383816, 23062910000001, 23062910000002, 23073110000004, 23073110000005, 23080410000009, 23080410000010, 23110810000004, 23110810000006, 26189904743688, 26189906884740, 26189902158148, 26189892980804, 26348957523592, 26189584793928, 26189861239876, 23120810000006, 23120810000007, 26420782366532, 26420784603140,
}

type MaterialAudit struct {
	adxCreativeClusterRedis redis.Client
	adxCreativeKV           db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative]
}

func NewMaterialAudit(adxCreativeKV db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative]) *MaterialAudit {
	return &MaterialAudit{
		adxCreativeKV: adxCreativeKV,
	}
}

func (m *MaterialAudit) Enable(dsp *adxdsp.AdxDsp) bool {
	return dsp.AuditType != adxdsp.AuditTypeNoAudit
}

func (m *MaterialAudit) AuditCreative(ctx context.Context, dsp *adxdsp.AdxDsp, creativeID string) *adx_dsp_thrift.AdxCreative {
	ctx, cancel := context.WithTimeout(ctx, time.Millisecond*20)
	defer cancel()
	result, _ := m.adxCreativeKV.Get(ctx, adxcreativedb.Key{DspID: dsp.ID, CreativeID: creativeID})
	if result == nil {
		return nil
	}
	return result
}

func (m *MaterialAudit) IsValid(creativeInfo *adx_dsp_thrift.AdxCreative, dsp *adxdsp.AdxDsp) bool {

	if dsp.AuditType == adxdsp.AuditTypeStrict {
		if creativeInfo != nil && creativeInfo.Status == auditStatusPassed {
			return true
		} else {
			return false
		}
	}

	if dsp.AuditType == adxdsp.AuditTypeLoose {
		if creativeInfo != nil && creativeInfo.Status == auditStatusRefused {
			return false
		} else {
			return true
		}
	}
	return true
}

func (m *MaterialAudit) ReplaceCreative(creativeInfo *adx_dsp_thrift.AdxCreative, bid *albert.Bid, order *adxorder.AdxOrder) {
	if creativeInfo == nil {
		return
	}
	if creativeInfo.Status == auditStatusRefused {
		return
	}
	if creativeInfo.Asset != nil {
		m.replaceMaterial(creativeInfo, bid)
	}

	inDynamicLandingURLDealIDs := slices.Contains(dynamicLandingURLDealIDs, order.DealID)
	if !order.Info.EnableDynamicLandingURL() && !inDynamicLandingURLDealIDs && creativeInfo.Asset.GetLandingURL() != "" {
		bid.LandingUrl = creativeInfo.Asset.GetLandingURL()
	}

	if (!inDynamicLandingURLDealIDs || bid.GetDeeplink() == "") && creativeInfo.Asset.GetDeeplinkURL() != "" {
		bid.Deeplink = creativeInfo.Asset.GetDeeplinkURL()
	}

	if order.Extension != nil && order.Extension.RealtimeLanding != nil && typeconv.ToValue(order.Extension.RealtimeLanding) {
		if creativeInfo.Asset.GetLandingURL() != "" {
			bid.LandingUrl = creativeInfo.Asset.GetLandingURL()
		}
		if creativeInfo.Asset.GetDeeplinkURL() != "" {
			bid.Deeplink = creativeInfo.Asset.GetDeeplinkURL()
		}
	}
}

func (m *MaterialAudit) replaceMaterial(creativeInfo *adx_dsp_thrift.AdxCreative, bid *albert.Bid) {
	if creativeInfo.Asset.GetBrand() != "" {
		bid.AdName = typeconv.ToValue(creativeInfo.Asset.Brand)
	}
	if creativeInfo.Asset.GetBrandLogo() != "" {
		bid.LogoUrl = typeconv.ToValue(creativeInfo.Asset.BrandLogo)
	}
	if creativeInfo.Asset.GetTitle() != "" {
		bid.Title = typeconv.ToValue(creativeInfo.Asset.Title)
	}
	if creativeInfo.Asset.GetDescription() != "" {
		bid.Description = typeconv.ToValue(creativeInfo.Asset.Description)
	}
	if bid.GetMaterial() == nil {
		bid.Material = &albert.Material{
			Videos: make([]*albert.Video, 0),
			Images: make([]*albert.Image, 0),
		}
	}
	videos := make([]*albert.Video, 0)

	fistImg := creativeInfo.Asset.GetImage()
	if len(creativeInfo.Asset.LaunchVideo) > 0 {
		for index, video := range creativeInfo.Asset.LaunchVideo {
			videoInfo := &albert.Video{
				Width:   video.GetWidth(),
				Height:  video.GetHeight(),
				VideoId: strconv.FormatInt(video.GetVideoID(), 10),
				Key:     "videov2",
			}
			if index < len(creativeInfo.Asset.LaunchGallery) {
				videoInfo.CoverUrl = creativeInfo.Asset.LaunchGallery[index].GetImage()
				videoInfo.CoverWidth = creativeInfo.Asset.LaunchGallery[index].GetWidth()
				videoInfo.CoverHeight = creativeInfo.Asset.LaunchGallery[index].GetHeight()
			}
			if videoInfo.CoverUrl == "" {
				videoInfo.CoverUrl = fistImg
			}
			videos = append(videos, videoInfo)
		}
	}

	if creativeInfo.Asset.GetVideoID() > 0 {
		videoInfo := &albert.Video{
			VideoId:  strconv.FormatInt(creativeInfo.Asset.GetVideoID(), 10),
			Key:      "videoid",
			CoverUrl: fistImg,
		}
		videos = append(videos, videoInfo)
	}
	if len(videos) > 0 {
		bid.GetMaterial().Videos = videos
		bid.GetMaterial().Images = nil
		return
	}

	images := make([]*albert.Image, 0)
	for _, image := range creativeInfo.Asset.LaunchGallery {
		img := &albert.Image{
			Url:    image.GetImage(),
			Width:  image.GetWidth(),
			Height: image.GetHeight(),
			Key:    "imgv2",
		}
		images = append(images, img)
	}

	if fistImg != "" {
		img := &albert.Image{
			Url: fistImg,
			Key: "img",
		}
		images = append(images, img)
	}

	if len(creativeInfo.Asset.Gallery) >= 3 {
		images = append(images, &albert.Image{
			Url:    creativeInfo.Asset.Gallery[0].GetImage(),
			Width:  creativeInfo.Asset.Gallery[0].GetWidth(),
			Height: creativeInfo.Asset.Gallery[0].GetHeight(),
			Key:    "img",
		})

		images = append(images, &albert.Image{
			Url:    creativeInfo.Asset.Gallery[1].GetImage(),
			Width:  creativeInfo.Asset.Gallery[1].GetWidth(),
			Height: creativeInfo.Asset.Gallery[1].GetHeight(),
			Key:    "img2",
		})

		images = append(images, &albert.Image{
			Url:    creativeInfo.Asset.Gallery[2].GetImage(),
			Width:  creativeInfo.Asset.Gallery[2].GetWidth(),
			Height: creativeInfo.Asset.Gallery[2].GetHeight(),
			Key:    "img3",
		})
	}

	if creativeInfo.Asset.GetImageBottom() != "" {
		images = append(images, &albert.Image{
			Url: creativeInfo.Asset.GetImageBottom(),
			Key: "img2",
		})
	}
	if len(images) > 0 {
		bid.GetMaterial().Images = images
	}
}
