package preview

import (
	"context"
	"fmt"
	"runtime/debug"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxpreviewdb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const unknowDesc = "unknow"

const (
	thirdPreviewCache      = "third_preview:%s:%d:%s"
	thirdPreviewCountCache = "third_preview_count:%s:%d"
	thirdPreviewMockCache  = "third_mock:%s"
)

type PreviewCache struct {
	previewCache *adxpreviewdb.RedisDB
}

func NewPreviewCache(previewCache *adxpreviewdb.RedisDB) *PreviewCache {
	return &PreviewCache{
		previewCache: previewCache,
	}
}

func (p *PreviewCache) GetMockPreviewResponse(ctx context.Context, key string) (*albert.BidResponse, error) {

	mockPreview := fmt.Sprintf(thirdPreviewMockCache, key)
	if mockPreview == "" {
		return nil, nil
	}
	resStr := p.previewCache.GetPreviewResponse(ctx, mockPreview)
	if resStr == "" {
		return nil, nil
	}
	response := &albert.BidResponse{}
	err := json.Unmarshal(byteconv.StringToBytes(resStr), response)
	return response, err
}

func (p *PreviewCache) GetPreviewResponse(ctx context.Context, date, cid string, dealID int64) (*albert.BidResponse, error) {
	thirdPreviewResponseKey := fmt.Sprintf(thirdPreviewCache, date, dealID, cid)
	resStr := p.previewCache.GetPreviewResponse(ctx, thirdPreviewResponseKey)
	if resStr == "" {
		return nil, nil
	}
	response := &albert.BidResponse{}
	err := json.Unmarshal(byteconv.StringToBytes(resStr), response)
	return response, err
}

func (p *PreviewCache) SetPreviewResponse(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, response *albert.BidResponse, item *model.FrameItem, dealID int64) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "setPreviewResponse panic: %v %s", r, debug.Stack())
		}
	}()

	reqCtx := requestCtx.GetBizContext()
	if adxModel.IsLaunchPrefetch(reqCtx.ZoneID, reqCtx.Prefetch) {
		return
	}
	adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
	if adxIt.Reason != adxItem.Ok {
		return
	}
	cid := p.genCid(reqCtx.PlatformType, adxIt.Creatives[0])
	date := reqCtx.Timestamp.Format("20060102")
	thirdCountKey := fmt.Sprintf(thirdPreviewCountCache, date, dealID)

	thirdCacheCnt, err := p.previewCache.GetPreviewThirdCount(ctx, thirdCountKey)
	if err != nil {
		log.Error(ctx, err)
	}
	if thirdCacheCnt > 200 {
		statsd.Increment(fmt.Sprintf(adxModel.PreviewCacheOverMetricsBucket, reqCtx.ZoneID, dealID))
		return
	}
	if len(cid) > 0 {
		bidResponseByte, _ := json.Marshal(response)
		thirdPreviewResponseKey := fmt.Sprintf(thirdPreviewCache, date, dealID, cid)
		p.previewCache.SetPreviewResponse(ctx, thirdPreviewResponseKey, string(bidResponseByte))

		p.previewCache.SetPreviewThirdKeywords(ctx, thirdCountKey, cid, p.genKeywordResp(requestCtx, user, adxIt.Creatives[0]))
	} else {
		statsd.Increment(fmt.Sprintf(adxModel.PreviewCacheNoCreativeMetricsBucket, reqCtx.ZoneID, dealID))
	}
}

func (p *PreviewCache) genCid(platform int64, creative *adxItem.Creative) string {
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
		return fmt.Sprintf("%s:%d", crypto.MD5([]byte(*cid)), platform)
	}
	return ""
}

func (p *PreviewCache) genKeywordResp(requestCtx *model.FrameRequestContext, frameUser *model.FrameUser, creative *adxItem.Creative) string {
	reqCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	user := frameUser.GetBizUser()
	fullSize := unknowDesc
	if adxCtx.AdSize != nil {
		fullSize = *adxCtx.AdSize
	}
	nonFullSize := unknowDesc
	if adxCtx.NonFullSize != nil && adxCtx.AdSize != nil {
		nonFullSize = *adxCtx.AdSize
	}
	brand := unknowDesc
	if user.DeviceInfo != nil && user.DeviceInfo.Brand != "" {
		brand = user.DeviceInfo.Brand
	}
	deiveModel := unknowDesc
	if user.DeviceInfo != nil && user.DeviceInfo.Model != "" {
		deiveModel = user.DeviceInfo.Model
	}
	creativeSize := unknowDesc
	if creative.ImageRatioExt != nil {
		creativeSize = fmt.Sprintf("%dx%d", creative.ImageRatioExt.Width, creative.ImageRatioExt.Height)
	}
	keywordDesc := fmt.Sprintf("手机型号：%s %s(适配全屏尺寸：%s，非全屏尺寸: %s), 已选图片尺寸：%s", brand, deiveModel, fullSize, nonFullSize, creativeSize)
	cacheKeyword := &CacheRespKeyword{
		Title:       creative.Title,
		Desc:        creative.Description,
		Image:       creative.Image,
		ImageRatio:  &creativeSize,
		KeywordDesc: &keywordDesc,
	}

	if cacheKeyword.Image == nil || len(*cacheKeyword.Image) == 0 {
		cacheKeyword.Image = creative.ImageBottom
	}
	b, _ := json.Marshal(cacheKeyword)
	return string(b)
}
