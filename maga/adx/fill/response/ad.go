package response

import (
	"encoding/base64"
	"encoding/binary"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (f *Fill) buildAd(requestCtx *model.FrameRequestContext, item *adxItem.Item, isNext bool, adZoneID int64) *assigner_thrift.Ad {
	if isNext && item.PartyID == adxItem.PartyIDZplus {
		return nil
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppFollowFeed {
		return nil
	}

	ad := &assigner_thrift.Ad{
		ID:                    item.ID,
		Name:                  item.Name,
		Category:              item.Category,
		AdVerb:                item.AdVerb,
		Template:              typeconv.ToPointer(item.Template),
		ImpressionTracks:      item.ImpressionTracks,
		ClickTracks:           item.ClickTracks,
		ExternalClickURL:      item.ExternalClickURL,
		ConversionTracks:      item.ConversionTracks,
		ViewTracks:            item.ViewTracks,
		CloseTracks:           item.CloseTracks,
		RevertCloseTrack:      item.RevertCloseTrack,
		VideoTracks:           item.VideoTracks,
		DebugTracks:           item.DebugTracks,
		EffectTracks:          item.EffectTracks,
		ZaAdInfo:              item.ZaAdInfo,
		ZaAdInfoJSON:          item.ZaAdInfoJSON,
		LandPrefetch:          item.LandPrefetch,
		NativePrefetch:        true,
		IsNewWebview:          true,
		DisplayAdvertisingTag: true,
		ExperimentInfo:        item.ExperimentInfo,
		IsWebp:                false,
		DownloadSilent:        item.DownloadSilent,
		IsEvergreen:           item.IsEvergreen,
		PartyID:               typeconv.ToPointer(item.PartyID),
		IsSpeeding:            item.IsSpeeding,
		CdnMap:                item.CdnMap,
		ExtraConversionTracks: item.ExtraConversionTracks,
	}

	if item.Style != nil && typeconv.ToValue(item.Style) != "" {
		ad.Style = item.Style
	}
	if item.DisplayAdvertisingTag != nil {
		ad.DisplayAdvertisingTag = typeconv.ToValue(item.DisplayAdvertisingTag)
	}

	if item.IsNewWebview != nil {
		ad.IsNewWebview = typeconv.ToValue(item.IsNewWebview)
	}
	if adZoneID == int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH) {
		ad.IsWebp = true
	}
	if len(ad.ViewTracks) > 0 {
		ad.ViewTrack = typeconv.ToPointer(ad.ViewTracks[0])
	}
	if len(ad.CloseTracks) > 0 {
		ad.CloseTrack = typeconv.ToPointer(ad.CloseTracks[0])
	}
	if len(item.ConversionTrackJs) > 0 {
		ad.ConversionTrackJs = typeconv.ToPointer(item.ConversionTrackJs[0])
	}
	ad.Creatives = f.fillAdCreative(item.Creatives, requestCtx.GetBizContext().PlatformType, requestCtx.GetBizContext().ClientVersion)
	if adxModel.IsLaunchZone(adZoneID) {

		if len(item.Creatives) != 0 && item.Creatives[0].ThirdCreativeID != nil {
			c := item.Creatives[0]
			ad.ID = f.getSpecialLaunchADID(ad.ID, typeconv.ToValue(c.ThirdCreativeID))
		}
	}
	return ad
}

func (f *Fill) fillAdCreative(creatives []*adxItem.Creative, platform int64, version string) []*assigner_thrift.Creative {
	adCreative := make([]*assigner_thrift.Creative, 0, len(creatives))
	for _, mc := range creatives {
		creative := &assigner_thrift.Creative{
			LandingURL:      mc.LandingURL,
			Image:           mc.Image,
			Image_2x:        mc.Image2x,
			VideoID:         mc.VideoID,
			Title:           mc.Title,
			Description:     mc.Description,
			Button:          mc.Button,
			ActionButton:    mc.ActionButton,
			ProtoInfo:       mc.ProtoInfo,
			Prefetch:        mc.Prefetch,
			Resource:        mc.Resource,
			AppPromotionURL: mc.AppPromotionURL,
			ImageBottom:     mc.ImageBottom,
			NativeURL:       mc.NativeURL,
			DeepURL:         mc.DeepURL,
			Recommend:       mc.Recommend,
			Sponsor:         mc.Sponsor,
			Activity:        mc.Activity,
			ShowNum:         mc.ShowNum,
			AppInfo:         mc.AppInfo,
			VideoWatchNum:   mc.VideoWatchNum,
			Window:          mc.Window,
			ThirdSdkInfo:    mc.ThirdSDKInfo,
			Canvas:          mc.Canvas,
			PackageName:     mc.PackageName,
			Icon:            mc.Icon,
		}
		if mc.VideoSpec != nil {
			creative.VideoInfo = &assigner_thrift.VideoInfo{
				PlayDuration: mc.VideoSpec.PlayDuration,
				Fullscreen:   mc.VideoSpec.FullScreen,
			}
		}
		if creative.Prefetch != nil {
			creative.Prefetch.ExpireTime = new(int64)
			*creative.Prefetch.ExpireTime = 0
		}
		if f.needReplaceLandingURL(platform, version) {
			creative.LandingURL = f.replaceLandingURL(creative.LandingURL)
		}
		if mc.Footer != nil {
			creative.Footer = &assigner_thrift.Element{
				Value:     mc.Footer.Value,
				ClickInfo: mc.Footer.ClickInfo,
			}
		}
		if mc.Cta != nil {
			creative.Cta = &assigner_thrift.Element{
				Value:     mc.Cta.Value,
				ClickInfo: mc.Cta.ClickInfo,
			}
		}
		if mc.Brand != nil && (mc.Brand.ID != 0 || mc.Brand.Name != "" || mc.Brand.Logo != "") {
			creative.Brand = &assigner_thrift.Brand{
				ID:        mc.Brand.ID,
				Name:      mc.Brand.Name,
				Logo:      mc.Brand.Logo,
				ClickInfo: mc.Brand.ClickInfo,
			}
		}
		if mc.TitleHighLight != nil {
			creative.Title = mc.TitleHighLight
		}
		if mc.DescriptionHighLight != nil {
			creative.Description = mc.DescriptionHighLight
		}
		for _, g := range mc.Gallery {
			creative.Gallery = append(creative.Gallery, &assigner_thrift.ImageAsset{URL: g.URL, Description: g.Description})
		}
		if mc.VideoData != nil {
			creative.ThirdVideo = &assigner_thrift.ThirdVideoInfo{
				Duration: mc.VideoData.Duration,
				Height:   mc.VideoData.Height,
				Width:    mc.VideoData.Width,
				Type:     mc.VideoData.Type,
				URL:      mc.VideoData.URL,
				VideoID:  mc.VideoData.VideoID,
			}

			if mc.VideoData.IsSetPlaylist() {
				creative.ThirdVideo.Playlist = &assigner_thrift.PlayList{}

				if mc.VideoData.Playlist.IsSetHd() {
					creative.ThirdVideo.Playlist.Hd = &assigner_thrift.VideoItem{
						URL:    mc.VideoData.Playlist.Hd.URL,
						Height: mc.VideoData.Playlist.Hd.Height,
						Width:  mc.VideoData.Playlist.Hd.Width,
					}
				}

				if mc.VideoData.Playlist.IsSetLd() {
					creative.ThirdVideo.Playlist.Ld = &assigner_thrift.VideoItem{
						URL:    mc.VideoData.Playlist.Ld.URL,
						Height: mc.VideoData.Playlist.Ld.Height,
						Width:  mc.VideoData.Playlist.Ld.Width,
					}
				}

				if mc.VideoData.Playlist.IsSetSd() {
					creative.ThirdVideo.Playlist.Sd = &assigner_thrift.VideoItem{
						URL:    mc.VideoData.Playlist.Sd.URL,
						Height: mc.VideoData.Playlist.Sd.Height,
						Width:  mc.VideoData.Playlist.Sd.Width,
					}
				}
			}
		}
		if mc.ImageRatioExt != nil {
			creative.ImageRatioExtra = &assigner_thrift.ImageRatio{
				Width:  mc.ImageRatioExt.Width,
				Height: mc.ImageRatioExt.Height,
			}
		}
		adCreative = append(adCreative, creative)
	}
	return adCreative
}

func (f *Fill) getSpecialLaunchADID(adID int64, thirdCID string) int64 {
	if thirdCID == "" {
		return adID
	}
	md5str := crypto.MD5(byteconv.StringToBytes(thirdCID))
	cid := int64(binary.BigEndian.Uint64(byteconv.StringToBytes(md5str)))
	cid %= 10000 * 10000
	return adID*10000*10000 + cid
}

func (f *Fill) needReplaceLandingURL(platform int64, version string) bool {
	if platform != modelContext.PlatformTypeAndroid {
		return false
	}
	if version == "" {
		return false
	}
	if version != "5.7.1" && version != "5.7.2" {
		return false
	}
	return true
}

func (f *Fill) replaceLandingURL(landingURL string) string {
	prefix := "https://sugar.zhihu.com/track_landingpage?t="
	encodeURL := base64.URLEncoding.EncodeToString([]byte(landingURL))
	return prefix + encodeURL
}
