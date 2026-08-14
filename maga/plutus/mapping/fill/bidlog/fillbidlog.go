package bidlog

import (
	"context"
	"math/rand"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/go/base/kafka"
)

// @TYPE: feature
type FillBidLogLogic struct {
	*model.FrameMappingLogic

	Kafka              kafka.Producer `inject:"kafkaProducer"`
	BidLogSamplingRate int64          `inject:"logPercent"`
}

func (f *FillBidLogLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	f.MappingFunc = f.fill
	return f, nil
}

func (f *FillBidLogLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	if !(rand.Int63n(bidLogRateBase) < f.BidLogSamplingRate || requestCtx.GetBizContext().IsDebug) {
		return nil
	}
	f.writeBidLog(ctx, requestCtx, items)
	return nil
}

func (f *FillBidLogLogic) writeBidLog(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) {
	bidLog := make(map[string]string)
	bidLog["action_type"] = f.getActionType(ctx, requestCtx)
	bidLog["session_id"] = requestCtx.GetBizContext().PVID
	bidLog["time_stamp"] = cast.ToString(time.Now().Unix())
	bidLog["ad_zone_id"] = cast.ToString(requestCtx.GetBizContext().ZoneID)
	bidLog["platform"] = cast.ToString(requestCtx.GetBizContext().PlatformType)
	bidLog["app_type"] = cast.ToString(requestCtx.GetBizContext().AppType)
	if cityCode := requestCtx.GetBizContext().CityCode; cityCode != 0 {
		bidLog["city_code"] = cast.ToString(cityCode)
	}

	bidLog["bid_price_list"] = f.parseBidPriceList(ctx, requestCtx, items)

	f.send(requestCtx, bidLog) //nolint:contextcheck // 每次加载使用独立的 context
}

func (f *FillBidLogLogic) send(_ *model.FrameRequestContext, bidLog map[string]string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	bytes, _ := json.Marshal(bidLog)
	if e := f.Kafka.AsyncSend(ctx, &kafka.ProducerMessage{Value: bytes}); e != nil {
		log.Errorf(ctx, "write bid log[%s]", e.Error())
	}
}

func (f *FillBidLogLogic) parseBidPriceList(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) string {

	biddingList := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).BiddingList

	bids := make([]string, 0, len(biddingList))
	for _, biddingItem := range biddingList {
		bid := f.getEcpmBid(ctx, biddingItem)

		if win := f.findWin(biddingItem.GetBizItem().CreativeID, items); win != nil {
			bid["cost"] = cast.ToString(plutusModel.GetPrice(ctx, win))
		}
		biddingItemPandora := plutusItem.PlutusItem(biddingItem.GetBizItem().Pandora)
		if len(biddingItemPandora.CarouselItems) > 0 || biddingItemPandora.IsCarousel {
			bid["carousel_id"] = biddingItemPandora.CarouselID
		}
		bidStr, _ := json.Marshal(bid)
		bids = append(bids, string(bidStr))
	}
	return strings.Join(bids, ";")
}

func (f *FillBidLogLogic) findWin(creativeID int64, items []*model.FrameItem) *model.FrameItem {
	for _, item := range items {
		if item.GetBizItem().CreativeID == creativeID {
			return item
		}
		for _, carouselItem := range plutusItem.PlutusItem(item.GetBizItem().Pandora).CarouselItems {
			if carouselItem.GetBizItem().CreativeID == creativeID {
				return carouselItem
			}
		}
	}
	return nil
}

func (f *FillBidLogLogic) getEcpmBid(ctx context.Context, item *model.FrameItem) map[string]string {
	bid := make(map[string]string)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	bizItem := item.GetBizItem()
	var similarScore float64 = 0
	if pandoraItem.SimilarScore != nil {
		similarScore = *pandoraItem.SimilarScore
	}
	bid["cost_type"] = cast.ToString(bizItem.BidType)
	bid["ad_id"] = cast.ToString(bizItem.AdID)
	bid["creative_id"] = cast.ToString(bizItem.CreativeID)
	bid["ad_relevance"] = cast.ToString(pandoraItem.Ctr)
	bid["bid_price"] = cast.ToString(bizItem.BidPrice)
	bid["ecpm"] = cast.ToString(pandoraItem.EcpmScore)
	bid["similar_score"] = cast.ToString(similarScore)
	bid["rank_conv_rate"] = cast.ToString(pandoraItem.RankConvRate)
	bid["model_conv_rate"] = cast.ToString(pandoraItem.ModelConvRate)
	bid["conversion_price"] = cast.ToString(pandoraItem.IndexAd.GetConversionPrice())
	bid["rank_bid_price"] = cast.ToString(f.constructRankBidPrice(item))
	algFactors := plutusModel.ConstructAlgFactors(ctx, item)
	bid["alg_factors"] = cast.ToString(algFactors)
	if pandoraItem.IndexCreative.GetTemplateID() > 0 {
		bid["template_id"] = cast.ToString(pandoraItem.IndexCreative.GetTemplateID())
	}
	if bizItem.BidType == plutusModel.BidTypeOCPC && bizItem.OcpcStatus == plutusModel.OCPCStage2 && pandoraItem.EstimateBid > 0 {
		bid["ocpc_price"] = cast.ToString(pandoraItem.EstimateBid)
	}
	return bid
}

func (f *FillBidLogLogic) constructRankBidPrice(item *model.FrameItem) float64 {
	switch item.GetBizItem().BidType {
	case plutusModel.BidTypeOCPC:
		return plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid
	case plutusModel.BidTypeOCPM:
		return plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid
	}
	return 0
}
