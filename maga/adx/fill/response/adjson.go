package response

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

type adJSON struct {
	Ads              []*ad_v2.AdV2     `json:"ads,omitempty"`
	MobileExperiment map[string]string `json:"mobile_experiment,omitempty"`
}

type launchPrefetchTime struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}

type launchPrefetchVideoItem struct {
	URL *string `json:"url,omitempty"`
}

type launchPrefetchPlayList struct {
	Hd *launchPrefetchVideoItem `json:"hd,omitempty"`
}

type launchPrefetchVideoInfo struct {
	VideoID  *string                 `json:"video_id,omitempty"`
	PlayList *launchPrefetchPlayList `json:"playlist,omitempty"`
}

type launchPrefetchButtonInfo struct {
	Img *string `json:"img,omitempty"`
}

type launchPrefetchDropMaterial struct {
	Image *string `json:"image,omitempty"`
}

type launchPrefetchAsset struct {
	Imgs         []string                    `json:"imgs,omitempty"`
	Buttons      []*launchPrefetchButtonInfo `json:"buttons,omitempty"`
	DropMaterial *launchPrefetchDropMaterial `json:"drop_material,omitempty"`
}

type launchPrefetchCreative struct {
	ID        *int64                   `json:"id,omitempty"`
	VideoInfo *launchPrefetchVideoInfo `json:"video_info,omitempty"`
	Asset     *launchPrefetchAsset     `json:"asset"`
}

type launchPrefetchAd struct {
	ID        int64                     `json:"id"`
	Style     *string                   `json:"style,omitempty"`
	Prefetch  *launchPrefetchTime       `json:"prefetch,omitempty"`
	Creatives []*launchPrefetchCreative `json:"creatives"`
}

type launchPrefetchAdJSON struct {
	Ads []interface{} `json:"ads,omitempty"`
}

func (f *Fill) isIntelSplice(ad *ad_v2.AdV2) bool {
	for _, c := range ad.Creatives {
		if c == nil {
			continue
		}
		if c.Asset.GetIntelSplice() {
			return true
		}
	}
	return false
}

func (f *Fill) toLaunchPrefetchAd(ad *ad_v2.AdV2) *launchPrefetchAd {
	prefetchAd := &launchPrefetchAd{}
	prefetchAd.ID = ad.ID
	prefetchAd.Style = ad.Style
	if ad.IsSetPrefetch() {
		prefetchAd.Prefetch = &launchPrefetchTime{
			StartTime: ad.GetPrefetch().StartTime,
			EndTime:   ad.GetPrefetch().EndTime,
		}
	}
	creatives := make([]*launchPrefetchCreative, 0, len(ad.Creatives))
	for _, c := range ad.Creatives {
		if c == nil {
			continue
		}
		creative := &launchPrefetchCreative{
			ID: c.ID,
		}
		if c.IsSetVideoInfo() && c.VideoInfo.IsSetPlaylist() && c.VideoInfo.Playlist.IsSetHd() {
			creative.VideoInfo = &launchPrefetchVideoInfo{
				VideoID: c.VideoInfo.VideoID,
				PlayList: &launchPrefetchPlayList{
					Hd: &launchPrefetchVideoItem{
						URL: c.VideoInfo.Playlist.Hd.URL,
					},
				},
			}
		}
		buttons := make([]*launchPrefetchButtonInfo, 0, len(c.Asset.Buttons))
		for _, button := range c.Asset.Buttons {
			if button == nil {
				continue
			}
			if button.IsSetImg() {
				buttons = append(buttons, &launchPrefetchButtonInfo{
					Img: button.Img,
				})
			}
		}
		creative.Asset = &launchPrefetchAsset{
			Imgs:    c.Asset.Imgs,
			Buttons: buttons,
		}
		if c.Asset.DropMaterial != nil {
			creative.Asset.DropMaterial = &launchPrefetchDropMaterial{Image: c.Asset.DropMaterial.Image}
		}
		creatives = append(creatives, creative)
	}
	prefetchAd.Creatives = creatives

	return prefetchAd
}

func (f *Fill) buildLaunchPrefetchAdJSON(ctx context.Context, ads []*ad_v2.AdV2) string {
	temp := make([]interface{}, 0, len(ads))
	for _, ad := range ads {
		if ad == nil {
			continue
		}
		if f.isIntelSplice(ad) {
			temp = append(temp, ad)
			continue
		}
		temp = append(temp, f.toLaunchPrefetchAd(ad))
	}
	if len(temp) == 0 {
		return ""
	}
	aj := &launchPrefetchAdJSON{
		Ads: temp,
	}
	bytes, err := json.Marshal(aj)
	if err != nil {
		log.Errorf(ctx, "buildLaunchPrefetchAdJson json.Marshal error: %s", err)
		return ""
	}
	return byteconv.BytesToString(bytes)
}

func (f *Fill) buildAdJSONString(ctx context.Context, requestCtx *model.FrameRequestContext, ads []*ad_v2.AdV2, zoneID int64) string {
	if adzone.AdZoneID(zoneID) == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH && requestCtx.GetBizContext().Prefetch && version.Compare(requestCtx.GetBizContext().ClientVersion, "8.32.0") {
		return f.buildLaunchPrefetchAdJSON(ctx, ads)
	}
	aj := &adJSON{}
	if len(ads) > 0 {
		aj.Ads = ads
	}
	if adxModel.IsLaunchRealtime(zoneID, requestCtx.GetBizContext().Prefetch) {

		aj.MobileExperiment = map[string]string{}
	}
	if aj.Ads == nil && aj.MobileExperiment == nil {
		return ""
	}
	bytes, err := json.Marshal(aj)
	if err != nil {
		log.Errorf(ctx, "buildAdJsonString json.Marshal error: %s", err)
		return ""
	}
	return byteconv.BytesToString(bytes)
}
