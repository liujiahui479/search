package response

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/db/adxctradjdb"
	"git.in.zhihu.com/ad-engine/tower/maga/db/rightslideconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverfrequencydb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/gaindb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/mimarketdirectlink"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/track"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: fill
type FillResponseLogic struct {
	*mapping.Paginator

	ParametersURL      string
	AnimateStyle       *AnimateStyle
	RightSlideConfigKV db.KV[rightslideconfig.Key, rightslideconfig.Value]                 `inject:"rightSlideConfigKV"`
	GainKV             db.KV[gaindb.Key, string]                                           `inject:"gainKV"`
	Ray                *tokendb.MysqlKV                                                    `inject:"tokenKV"`
	DeliverFrequencydb db.KV[deliverfrequencydb.Key, *deliverfrequencydb.DeliverFrequency] `inject:"deliverFrequencyKV"`
	CtrAdjRuleKV       *adxctradjdb.MysqlKV                                                `inject:"ctrAdjRuleKV"`

	TrackGenerator                  *track.Generator
	MiGenerateMarketDirectLinkTools *mimarketdirectlink.MiMarketDirectLinkTools
	QuickAPPPackageName             *map[int64]string
	RewardConfig                    *map[int64]*RewardConfig
}

type RewardConfig struct {
	Rate     int   `json:"rate"`
	MaxCount int64 `json:"max_count"`
	Duration int64 `json:"duration"`
}

type AnimateStyleConfig struct {
	SwitchTag        int64                   `json:"switch_tag"`
	Type             int64                   `json:"type"`
	ImageFile        string                  `json:"image_file"`
	VideoFile        string                  `json:"video_file"`
	Duration         int64                   `json:"duration"`
	Tips             string                  `json:"tips"`
	Distance         int64                   `json:"distance"`
	Delay            int64                   `json:"delay"`
	Rate             int                     `json:"rate"`
	PlatformZoneRate map[int64]map[int64]int `json:"platform_zone_ids"`
	ZoneIDs          []int64                 `json:"zone_ids"`
}

type zhihuAnimateStyleConfig struct {
	WipeStyle      *AnimateStyleConfig `json:"wipe_style"`
	RightSlide     *AnimateStyleConfig `json:"right_slide"`
	RightSlideZone []int64             `json:"right_slide_zone"`
	BlackBrand     []string            `json:"black_brand"`
}

type AnimateStyle struct {
	ZhihuConfig   *zhihuAnimateStyleConfig `json:"zhihu_config"`
	YanXuanConfig *AnimateStyleConfig      `json:"yanxuan_config"`
}

func (f *FillResponseLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.Paginator = mapping.NewPaginator(name, config)
	f.TrackGenerator = track.NewGenerator(config, f.Ray)
	f.MiGenerateMarketDirectLinkTools = mimarketdirectlink.NewMiGenerateMarketDirectLinkTools()
	f.ParametersURL = config["parametersURL"]
	f.Func = f.fill
	if err := apollo.Monitoring("application", "animate_style", apollo.ParseAsJSON[AnimateStyle], &f.AnimateStyle); err != nil {
		return nil, err
	}
	if err := apollo.Monitoring("application", "reward_config", apollo.ParseAsJSON[map[int64]*RewardConfig], &f.RewardConfig); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *FillResponseLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	response := assigner_engine_thrift.NewResponse()
	response.Ads = f.constructAds(ctx, requestCtx, user, items)
	response.AdsV2 = f.constructAdsV2(ctx, requestCtx, user, items)
	f.adjustResponse(requestCtx, response)
	response.Msg = f.getMessage(requestCtx)
	response.AdPosition = plutusContext.GetRespAdPosition(ctx, requestCtx, user)
	response.NewAds_ = f.constructNewAds(ctx, requestCtx, user, items, response.AdsV2)
	if len(response.AdsV2) == 0 {
		response.Ads = nil
		response.NewAds_ = nil
	}
	requestCtx.GetBizContext().Response = response
	return items, nil
}

func (f *FillResponseLogic) adjustResponse(requestCtx *model.FrameRequestContext, response *assigner_engine_thrift.Response) {
	if len(response.AdsV2) != 0 {
		return
	}

	if zone.IsMustAdjsonZone(requestCtx.GetBizContext().ZoneID) ||
		(zone.IsAppAdjsonZone(requestCtx.GetBizContext().ZoneID) &&
			f.appOnlyAdjsonVersion(requestCtx.GetBizContext().PlatformType, requestCtx.GetBizContext().ClientVersion)) {
		if len(response.Ads) > 0 {
			response.Msg = typeconv.ToPointer(plutusModel.MsgAdV2Empty)
		}
		response.DeliverCb = nil
		response.Ads = nil
	}
}

func (f *FillResponseLogic) getMessage(requestCtx *model.FrameRequestContext) *string {
	msg := "success"
	if noAd := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd; noAd != "" {
		msg = noAd
	}

	if requestCtx.GetBizContext().Prefetch || (msg == "success") {
		return typeconv.ToPointer(msg)
	}

	return typeconv.ToPointer(msg)
}
