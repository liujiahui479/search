package ad

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (a *Ad) assetSpec(ctx context.Context, reqContext *model.FrameRequestContext, bid *albert.Bid, creative *item.Creative, videoInfo *albert.Video, thirdInfo *third.ThirdInfo) *item.Creative {
	creativeValidates := make([]func() string, 0, len(thirdInfo.ZhiHuTemplate.AssetSpec))
	creativeValidates = append(creativeValidates, creative.ValidateLanding)
	img1Url := a.constructImage(reqContext, bid, videoInfo, thirdInfo.ZhiHuTemplate)
	title, description := a.formatTitle(thirdInfo.AdxOrder, bid.GetTitle(), bid.GetDescription())
	for _, field := range thirdInfo.ZhiHuTemplate.AssetSpec {
		switch field.Name {
		case template.CreativeBrandName:
			creative.Brand.Name = a.constructBrandName(bid, thirdInfo.AdxDsp, thirdInfo.AdxOrder)
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateBrandName)
			}
		case template.CreativeBrandLogo:
			creative.Brand.Logo = a.constructBrandLogo(bid, thirdInfo.AdxDsp, thirdInfo.AdxOrder)
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateBrandLogo)
			}
		case template.CreativeTitle:
			if len(title) > 0 {
				creative.Title = typeconv.ToPointer(title)
			}
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateTitle)
			}
		case template.CreativeDescription:
			if len(description) > 0 {
				creative.Description = typeconv.ToPointer(description)
			}
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateDescription)
			}
		case template.CreativeGifImage:
			if gif := a.constructGIF(bid); gif != "" {
				creative.Image = typeconv.ToPointer(gif)
				creative.GifImage = typeconv.ToPointer(gif)
			}
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateGIFImage)
			}
		case template.CreativeImage:
			creative.Image = typeconv.ToPointer(img1Url)
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateImage)
			}
		case template.CreativeImageBottom:
			creative.ImageBottom = typeconv.ToPointer(a.constructImageBottom(bid, img1Url))
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateImageBottom)
			}
		case template.CreativeGallery:
			gallery := a.constructImageGallery(bid, img1Url)
			if len(gallery) >= 3 {
				creative.Gallery = gallery
			}
			if field.Required {
				creativeValidates = append(creativeValidates, creative.ValidateGallery)
			}
		case template.CreativeVideoID:
			creative.VideoData = a.constructVideoData(bid, videoInfo, thirdInfo.AdxDsp, thirdInfo.ZhiHuTemplate)
			if thirdInfo.AdxDsp.TransferClass == "rtb" {
				creative.VideoID = a.constructVideoID(ctx, videoInfo, thirdInfo)
			}
			if thirdInfo.AdxDsp.IsTTDDSP() {
				creativeValidates = append(creativeValidates, creative.ValidateThirdVideoData)
			}
			if field.Required {
				if thirdInfo.AdxDsp.IsTanxDSP() {
					creativeValidates = append(creativeValidates, creative.ValidateVideoData)
				} else if thirdInfo.AdxDsp.TransferClass == "rtb" {
					creativeValidates = append(creativeValidates, creative.ValidateVideoID)
				}
			}
		}
	}
	creative.Coupon = a.constructCoupon(bid)
	creative.CreativeValidates = creativeValidates
	return creative
}

func (a *Ad) formatTitle(adxOrder *adxorder.AdxOrder, title, description string) (string, string) {
	if adxOrder.GetSaleType() != adxorder.SaleTypeRTB {
		return title, description
	}

	if utf8.RuneCountInString(title) <= 8 && utf8.RuneCountInString(description) > 8 {
		title = description
		description = ""
	} else if utf8.RuneCountInString(title) > 8 && title == description {
		description = ""
	}
	return title, description
}

func (a *Ad) getLaunchImage(reqContext *model.FrameRequestContext, bid *albert.Bid, zhihuTemplate *template.ZhiHuTemplate) string {
	adxCtx := adxContext.AdxContext(reqContext.GetBizContext().Pandora)
	if adxCtx.LaunchSetting == nil {
		return ""
	}
	sizeWrapper := make([]*launch.SizeWrapper, 0, len(bid.GetMaterial().GetImages()))

	for _, img := range bid.GetMaterial().GetImages() {
		imageURL := strings.Trim(img.GetUrl(), " ")
		if imageURL == "" || img.Key != materialKeyImgV2 {
			continue
		}
		sizeWrapper = append(sizeWrapper, &launch.SizeWrapper{
			Value: img.GetUrl(),
			Size: &launch.Size{
				Width:  img.GetWidth(),
				Height: img.GetHeight(),
			},
		})
	}

	if len(sizeWrapper) == 0 {
		for _, video := range bid.GetMaterial().GetVideos() {
			imageURL := strings.Trim(video.GetCoverUrl(), " ")
			if imageURL == "" || video.Key != materialKeyVideoV2 {
				continue
			}
			sizeWrapper = append(sizeWrapper, &launch.SizeWrapper{
				Value: imageURL,
				Size: &launch.Size{
					Width:  video.GetCoverWidth(),
					Height: video.GetCoverHeight(),
				},
			})
		}
	}
	if len(sizeWrapper) == 0 {
		return ""
	}
	if zhihuTemplate.Info.GetFullScreen() {
		imageURL, _ := launch.SizeSelectString(sizeWrapper, adxCtx.LaunchSetting.Size)
		return imageURL
	}
	imageURL, _ := launch.SizeSelectString(sizeWrapper, adxCtx.LaunchSetting.HalfSize)
	return imageURL
}

func (a *Ad) constructImage(reqContext *model.FrameRequestContext, bid *albert.Bid, videoInfo *albert.Video, zhihuTemplate *template.ZhiHuTemplate) string {
	if videoInfo != nil && videoInfo.GetUrl() != "" {
		return videoInfo.GetCoverUrl()
	}

	if launchImg := a.getLaunchImage(reqContext, bid, zhihuTemplate); launchImg != "" {
		return launchImg
	}
	if len(bid.GetMaterial().GetImages()) != 0 {
		imgInfo := a.getImageFirstValue(bid, materialKeyImg)
		if imgInfo.GetUrl() != "" {
			return imgInfo.GetUrl()
		}
	}
	if len(bid.GetMaterial().GetVideos()) != 0 {
		video := a.getVideoFirstValue(bid, materialKeyVideoID)
		if video == nil {
			return ""
		}
		return video.GetCoverUrl()
	}
	return ""
}

func (a *Ad) constructBrandName(bid *albert.Bid, dsp *adxdsp.AdxDsp, order *adxorder.AdxOrder) string {
	brandName := dsp.GetBrandName()
	if dsp.IsBrand() && bid.GetAdName() != "" {
		brandName = typeconv.ToPointer(bid.GetAdName())
	} else if order.GetSaleType() == adxorder.SaleTypeRTB && bid.GetAdName() != "" && bid.GetLogoUrl() != "" {
		brandName = typeconv.ToPointer(bid.GetAdName())
	} else if order.GetSaleType() == adxorder.SaleTypeRTB && bid.GetApp().GetName() != "" && bid.GetApp().GetIconUrl() != "" {
		brandName = typeconv.ToPointer(bid.GetApp().GetName())
	}
	if brandName == nil || *brandName == "" {
		return ""
	}
	nameTrim := strings.Trim(*brandName, " ")
	if nameTrim == "" {
		return ""
	}
	return typeconv.ToValue(brandName)
}

func (a *Ad) constructBrandLogo(bid *albert.Bid, dsp *adxdsp.AdxDsp, order *adxorder.AdxOrder) string {
	brandLogo := dsp.GetBrandLogo()
	if dsp.IsBrand() && bid.GetLogoUrl() != "" {
		brandLogo = typeconv.ToPointer(bid.GetLogoUrl())
	} else if order.GetSaleType() == adxorder.SaleTypeRTB && bid.GetLogoUrl() != "" && bid.GetAdName() != "" {
		brandLogo = typeconv.ToPointer(bid.GetLogoUrl())
	} else if order.GetSaleType() == adxorder.SaleTypeRTB && bid.GetApp().GetName() != "" && bid.GetApp().GetIconUrl() != "" {
		brandLogo = typeconv.ToPointer(bid.GetApp().GetIconUrl())
	}
	if brandLogo == nil || *brandLogo == "" {
		return ""
	}
	logoTrim := strings.Trim(*brandLogo, " ")
	if logoTrim == "" {
		return ""
	}
	return typeconv.ToValue(brandLogo)
}

func (a *Ad) constructGIF(bid *albert.Bid) string {
	if len(bid.GetMaterial().GetImages()) == 0 {
		return ""
	}
	imgInfo := a.getImageFirstValue(bid, materialKeyGIF)
	if imgInfo == nil {
		return ""
	}
	return imgInfo.GetUrl()
}

func (a *Ad) constructImageBottom(bid *albert.Bid, imageBottom string) string {
	img2 := a.getImageFirstValue(bid, materialKeyImg2)
	if img2.GetUrl() != "" {
		return img2.GetUrl()
	}
	return imageBottom
}

func (a *Ad) getImageFirstValue(bid *albert.Bid, key string) *albert.Image {
	if len(bid.GetMaterial().GetImages()) == 0 {
		return nil
	}
	for _, img := range bid.GetMaterial().GetImages() {
		imgURL := strings.Trim(img.GetUrl(), " ")
		if imgURL == "" {
			continue
		}
		if img.Key == key {
			return img
		}
	}
	return nil
}

func (a *Ad) constructImageGallery(bid *albert.Bid, img1 string) []*assigner_thrift.ImageAsset {
	gallery := make([]*assigner_thrift.ImageAsset, 0, 3)
	if img1 != "" {
		gallery = append(gallery, &assigner_thrift.ImageAsset{URL: img1})
	}
	if img2 := a.getImageFirstValue(bid, materialKeyImg2); img2 != nil {
		gallery = append(gallery, &assigner_thrift.ImageAsset{URL: img2.GetUrl()})
	}
	if img3 := a.getImageFirstValue(bid, materialKeyImg3); img3 != nil {
		gallery = append(gallery, &assigner_thrift.ImageAsset{URL: img3.GetUrl()})
	}
	return gallery
}

func (a *Ad) constructVideoID(ctx context.Context, videoInfo *albert.Video, thirdInfo *third.ThirdInfo) *int64 {
	vid, _ := strconv.ParseInt(videoInfo.GetVideoId(), 10, 64)
	if vid > 0 {
		return typeconv.ToPointer(vid)
	}
	videoIDTrim := strings.Trim(videoInfo.GetVideoId(), " ")
	if videoIDTrim == "" {
		return nil
	}
	id, err := strconv.ParseInt(videoIDTrim, 10, 64)
	if err != nil {
		log.Errorf(ctx, "bad video id %s, err: %v zhihutemplate id :%d deal id :%d", videoIDTrim, err, thirdInfo.ZhiHuTemplate.ID, thirdInfo.AdxOrder.DealID)
		return nil
	}
	return typeconv.ToPointer(id)
}

func (a *Ad) constructVideoData(bid *albert.Bid, videoInfo *albert.Video, dsp *adxdsp.AdxDsp, zhihuTemplate *template.ZhiHuTemplate) *ad_v2.VideoInfo {
	if zhihuTemplate.IsGloryFeedVideo() && dsp.IsTanxDSP() {
		videoInfo = a.getVideoFirstValue(bid, materialKeyVideoV2)
	}
	if videoInfo == nil || videoInfo.GetUrl() == "" {
		return nil
	}
	videoID := videoInfo.GetVideoId()
	if videoID == "" {
		videoID = crypto.MD5(byteconv.StringToBytes(videoInfo.GetUrl()))
	}
	var isThird bool
	if dsp.IsTTDDSP() {
		isThird = true
	}
	return &ad_v2.VideoInfo{
		URL:               typeconv.ToPointer(videoInfo.GetCoverUrl()),
		Duration:          typeconv.ToPointer(videoInfo.GetDuration()),
		Height:            typeconv.ToPointer(videoInfo.GetHeight()),
		Width:             typeconv.ToPointer(videoInfo.GetWidth()),
		VideoID:           typeconv.ToPointer(videoID),
		ShowMakerEntrance: typeconv.ToPointer(false),
		Type:              typeconv.ToPointer("video"),
		IsThird:           typeconv.ToPointer(isThird),
		Playlist: &ad_v2.PlayList{
			Hd: a.buildVideoItem(videoInfo, "hd"),
			Ld: a.buildVideoItem(videoInfo, "ld"),
			Sd: a.buildVideoItem(videoInfo, "sd"),
		},
	}
}

func (a *Ad) buildVideoItem(videoInfo *albert.Video, quality string) *ad_v2.VideoItem {
	return &ad_v2.VideoItem{
		URL:      typeconv.ToPointer(videoInfo.GetUrl()),
		Duration: typeconv.ToPointer(videoInfo.GetDuration()),
		Height:   typeconv.ToPointer(videoInfo.GetHeight()),
		Width:    typeconv.ToPointer(videoInfo.GetWidth()),
		Quality:  typeconv.ToPointer(quality),
		Format:   typeconv.ToPointer("mp4"),
	}
}

func (a *Ad) getVideoInfo(reqContext *model.FrameRequestContext, bid *albert.Bid, zhihuTemplate *template.ZhiHuTemplate) *albert.Video {
	videoInfo := a.getVideoFirstValue(bid, materialKeyVideoID)
	launchVideoInfo := a.getLaunchVideo(reqContext, bid, zhihuTemplate)
	if launchVideoInfo != nil {
		videoInfo = launchVideoInfo
	}
	return videoInfo
}

func (a *Ad) isHuaWeiBlockedCreative(dsp *adxdsp.AdxDsp, creativeID string) bool {
	return dsp.ID == adxdsp.DspIDHuaWei && (creativeID == "380899147" || creativeID == "380899146")
}

func (a *Ad) getLaunchVideo(reqContext *model.FrameRequestContext, bid *albert.Bid, zhihuTemplate *template.ZhiHuTemplate) *albert.Video {
	adxCtx := adxContext.AdxContext(reqContext.GetBizContext().Pandora)
	if adxCtx.LaunchSetting == nil {
		return nil
	}
	sizeWrapper := make([]*launch.SizeWrapper, 0, len(bid.GetMaterial().GetVideos()))
	videoInfo := map[string]*albert.Video{}
	for _, video := range bid.GetMaterial().GetVideos() {
		videoID := strings.Trim(video.GetVideoId(), " ")
		if videoID == "" || video.Key != materialKeyVideoV2 {
			continue
		}
		sizeWrapper = append(sizeWrapper, &launch.SizeWrapper{
			Value: videoID,
			Size: &launch.Size{
				Width:  video.GetWidth(),
				Height: video.GetHeight(),
			},
		})
		videoInfo[videoID] = video
	}
	if len(sizeWrapper) == 0 {
		return nil
	}

	var videoID string
	if zhihuTemplate.Info.GetFullScreen() {
		videoID, _ = launch.SizeSelectString(sizeWrapper, adxCtx.LaunchSetting.Size)
	} else {
		videoID, _ = launch.SizeSelectString(sizeWrapper, adxCtx.LaunchSetting.HalfSize)
	}
	if videoID == "" {
		return nil
	}
	return videoInfo[videoID]

}
