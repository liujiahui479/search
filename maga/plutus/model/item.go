package model

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
)

func GetPerformancePreferred(ctx context.Context, item *model.FrameItem) int64 {
	switch GetSuggestion(ctx, item) {
	case RankSuggestionFirst:
		return PerformancePreferredFirst
	case RankSuggestionCPC:
		return PerformancePreferredCPC
	case RankSuggestionMixBid:
		return PerformancePreferredMixBid
	case RankSuggestionBottom:
		return PerformancePreferredBottom
	default:
		return PerformancePreferredCPC
	}
}

func IsVideoCPMAd(bidType int64, templateName string) bool {
	return (bidType == BidTypeOCPM || bidType == BidTypeCPM) && templateName == creativedb.TemplateCardAppFeedVideo
}

func GetIndexAd(ctx context.Context, item *model.FrameItem) *plutus_adindex_thrift.Ad {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd
}

func SetIndexAd(ctx context.Context, item *model.FrameItem, value *plutus_adindex_thrift.Ad) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd = value
}

func GetIndexCreative(ctx context.Context, item *model.FrameItem) *plutus_adindex_thrift.CreativeInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative
}

func SetIndexCreative(ctx context.Context, item *model.FrameItem, value *plutus_adindex_thrift.CreativeInfo) {
	plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative = value
}

func GetCreativeInfo(ctx context.Context, item *model.FrameItem) *creativedb.AdCreativeInfo {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo
}

func ConstructAlgFactors(ctx context.Context, item *model.FrameItem) string {
	if algFactors := GetAlgFactors(ctx, item); len(algFactors) != 0 {
		bytes, _ := json.Marshal(algFactors)
		if len(bytes) == 0 {
			return ""
		}
		return string(bytes)
	}
	return ""
}
