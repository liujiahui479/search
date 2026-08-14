package model

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/addb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/iosappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/shownumdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skudb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
)

func GetAdID(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().AdID
}

func SetAdID(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().AdID = value
}

func GetCreativeID(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().CreativeID
}

func SetCreativeID(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().CreativeID = value
}

func GetUserID(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().UserID
}

func SetUserID(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().UserID = value
}

func GetCampaignID(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().CampaignID
}

func SetCampaignID(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().CampaignID = value
}

func GetBidType(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().BidType
}

func SetBidType(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().BidType = value
}

func GetOcpcStatus(ctx context.Context, item *model.FrameItem) int64 {
	return item.GetBizItem().OcpcStatus
}

func SetOcpcStatus(ctx context.Context, item *model.FrameItem, value int64) {
	item.GetBizItem().OcpcStatus = value
}

func GetBidPrice(ctx context.Context, item *model.FrameItem) float64 {
	return item.GetBizItem().BidPrice
}

func SetBidPrice(ctx context.Context, item *model.FrameItem, value float64) {
	item.GetBizItem().BidPrice = value
}

func GetDeliverID(ctx context.Context, item *model.FrameItem) string {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverID
}

func SetDeliverID(ctx context.Context, item *model.FrameItem, value string) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverID = value
}

func GetBottom(ctx context.Context, item *model.FrameItem) bool {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Bottom
}

func SetBottom(ctx context.Context, item *model.FrameItem, value bool) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Bottom = value
}

func GetParentAd(ctx context.Context, item *model.FrameItem) *addb.Ad {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ParentAd
}

func SetParentAd(ctx context.Context, item *model.FrameItem, value *addb.Ad) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ParentAd = value
}

func GetIOSAppInfo(ctx context.Context, item *model.FrameItem) *iosappdb.IOSAppInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).IOSAppInfo
}

func GetEcpmScore(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).EcpmScore
}

func SetEcpmScore(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).EcpmScore = value
}

func GetCtr(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Ctr
}

func SetCtr(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Ctr = value
}

func GetEstimateBid(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid
}

func SetEstimateBid(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid = value
}

func GetPrice(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Price
}

func SetPrice(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Price = value
}

func GetFactBidPrice(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).FactBidPrice
}

func SetFactBidPrice(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).FactBidPrice = value
}

func GetFactCtr(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).FactCtr
}

func SetFactCtr(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).FactCtr = value
}

func GetFactCvr(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).FactCvr
}

func SetFactCvr(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).FactCvr = value
}

func GetEstimateCpmBid(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid
}

func SetEstimateCpmBid(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid = value
}

func GetRankCVR(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).RankCVR
}

func SetRankCVR(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).RankCVR = value
}

func GetAlgFactors(ctx context.Context, item *model.FrameItem) map[string]string {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).AlgFactors
}

func SetAlgFactors(ctx context.Context, item *model.FrameItem, value map[string]string) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).AlgFactors = value
}

func GetModelCTR(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCTR
}

func SetModelCTR(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCTR = value
}

func GetModelCVR(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCVR
}

func SetModelCVR(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCVR = value
}

func SetPayScore(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).PayScore = value
}

func GetPayScore(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).PayScore
}

func GetRankConvRate(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).RankConvRate
}

func SetRankConvRate(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).RankConvRate = value
}

func GetModelConvRate(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelConvRate
}

func SetModelConvRate(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelConvRate = value
}

func GetFreqEcpm(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).FreqEcpm
}

func SetFreqEcpm(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).FreqEcpm = value
}

func GetSuggestion(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Suggestion
}

func SetSuggestion(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Suggestion = value
}

func GetRelValueBidEcpm(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).RelValueBidEcpm
}

func SetRelValueBidEcpm(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).RelValueBidEcpm = value
}

func GetSimilarScore(ctx context.Context, item *model.FrameItem) float64 {
	if ssp := plutusItem.PlutusItem(item.GetBizItem().Pandora).SimilarScore; ssp != nil {
		return *ssp
	}
	return 0
}

func GetSimilarScorePtr(ctx context.Context, item *model.FrameItem) *float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).SimilarScore
}

func SetSimilarScore(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).SimilarScore = &value
}

func GetVideoID(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).VideoID
}

func SetVideoID(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).VideoID = value
}

func GetRender(ctx context.Context, item *model.FrameItem) *creativedb.LogoInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Render
}

func SetRender(ctx context.Context, item *model.FrameItem, value *creativedb.LogoInfo) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Render = value
}

func GetVideoPrefetch(ctx context.Context, item *model.FrameItem) *video_board_thrift.VideoDownloadMeta {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).VideoPrefetch
}

func SetVideoPrefetch(ctx context.Context, item *model.FrameItem, value *video_board_thrift.VideoDownloadMeta) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).VideoPrefetch = value
}

func GetVideo(ctx context.Context, item *model.FrameItem) *video_board_thrift.VideoMeta {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Video
}

func SetVideo(ctx context.Context, item *model.FrameItem, value *video_board_thrift.VideoMeta) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Video = value
}

func GetSkuObj(ctx context.Context, item *model.FrameItem) *skudb.SkuInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).SkuObj
}

func SetSkuObj(ctx context.Context, item *model.FrameItem, value *skudb.SkuInfo) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).SkuObj = value
}

func GetShowNumInfo(ctx context.Context, item *model.FrameItem) *shownumdb.ShowNum {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ShowNumInfo
}

func SetShowNumInfo(ctx context.Context, item *model.FrameItem, value *shownumdb.ShowNum) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ShowNumInfo = value
}

func GetCurDateView(ctx context.Context, item *model.FrameItem) int {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).CurDateView
}

func SetCurDateView(ctx context.Context, item *model.FrameItem, value int) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).CurDateView = value
}

func GetCurDateClick(ctx context.Context, item *model.FrameItem) int {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).CurDateClick
}

func SetCurDateClick(ctx context.Context, item *model.FrameItem, value int) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).CurDateClick = value
}

func GetHistoryAllClick(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).HistoryAllClick
}

func SetHistoryAllClick(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).HistoryAllClick = value
}

func GetRTABidCoefficient(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).RTABidCoefficient
}

func SetRTABidCoefficient(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).RTABidCoefficient = value
}

func GetChildCheck(ctx context.Context, item *model.FrameItem) bool {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).ChildCheck
}

func SetChildCheck(ctx context.Context, item *model.FrameItem, value bool) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ChildCheck = value
}

func GetRankInfo(ctx context.Context, item *model.FrameItem) *plutusItem.RankCreativeInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).RankInfo
}

func SetRankInfo(ctx context.Context, item *model.FrameItem, value *plutusItem.RankCreativeInfo) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).RankInfo = value
}

func GetDeliverEcpmScore(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverEcpmScore
}

func SetDeliverEcpmScore(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverEcpmScore = value
}

func GetUserDeliverConf(ctx context.Context, item *model.FrameItem) *tokendb.UserDeliverConf {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).UserDeliverConf
}

func SetUserDeliverConf(ctx context.Context, item *model.FrameItem, value *tokendb.UserDeliverConf) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).UserDeliverConf = value
}

func GetDeliverIsCost(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverIsCost
}

func SetDeliverIsCost(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverIsCost = value
}

func GetDeliverIsClick(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverIsClick
}

func SetDeliverIsClick(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverIsClick = value
}

func GetDeliverImpCount(ctx context.Context, item *model.FrameItem) int64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverImpCount
}

func SetDeliverImpCount(ctx context.Context, item *model.FrameItem, value int64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverImpCount = value
}

func GetDeliverPrice(ctx context.Context, item *model.FrameItem) float64 {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverPrice
}

func SetDeliverPrice(ctx context.Context, item *model.FrameItem, value float64) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverPrice = value
}
