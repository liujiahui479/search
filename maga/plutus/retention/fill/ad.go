package fill

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/addb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"

	"github.com/chenyanchen/db"
)

type AdFill struct {
	AdKV db.KV[int64, *addb.Ad] `inject:"adKV"`
}

func (af *AdFill) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		creativeInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo
		if creativeInfo == nil {
			continue
		}
		ad, _ := af.AdKV.Get(ctx, creativeInfo.AdID)
		if ad == nil {
			continue
		}
		indexAd, indexCre := af.convertIndex(ad, creativeInfo.CreativeID)
		if indexAd == nil || indexCre == nil {
			continue
		}
		plutusModel.SetIndexAd(ctx, item, indexAd)
		plutusModel.SetIndexCreative(ctx, item, indexCre)
		plutusModel.SetAdID(ctx, item, int64(indexAd.AdID))
		plutusModel.SetUserID(ctx, item, int64(indexAd.UserID))
		plutusModel.SetCampaignID(ctx, item, int64(indexAd.CampaignID))
		plutusModel.SetBidType(ctx, item, int64(indexAd.BidType))
		if indexAd.IsSetOcpcStatus() {
			plutusModel.SetOcpcStatus(ctx, item, indexAd.GetOcpcStatus())
		}
		plutusModel.SetBidPrice(ctx, item, indexAd.BidPrice)
	}
	return nil
}

func (af *AdFill) convertIndex(ad *addb.Ad, creativeID int64) (*plutus_adindex_thrift.Ad, *plutus_adindex_thrift.CreativeInfo) {
	if ad == nil {
		return nil, nil
	}

	var creativeTemplate *addb.AdCreative
	creativeIDs := make([]int64, 0, len(ad.Creatives))
	for _, c := range ad.Creatives {
		if c == nil {
			continue
		}
		if int64(c.CreativeID) == creativeID {
			creativeTemplate = c
		}
		creativeIDs = append(creativeIDs, int64(c.CreativeID))
	}
	if creativeTemplate == nil {
		return nil, nil
	}

	thriftCreatives := make([]*plutus_adindex_thrift.CreativeInfo, 0, len(ad.Creatives))
	for _, c := range ad.Creatives {
		if c != nil {
			thriftCreatives = append(thriftCreatives, af.adCreativeToCreativeInfo(c))
		}
	}

	indexAd := &plutus_adindex_thrift.Ad{
		AdID:                 int32(ad.AdID),
		CampaignID:           int32(ad.CampaignID),
		UserID:               int32(ad.UserID),
		AdName:               ad.AdName,
		BidPrice:             ad.Price,
		BidType:              int32(ad.BidType),
		CreativeID:           creativeIDs,
		TemplateName:         ad.TemplateName,
		ProductID:            ad.ProductID,
		ProductUID:           ad.ProductUID,
		IndustryID:           ad.IndustryID,
		Creatives:            thriftCreatives,
		PositionIds:          append([]int64(nil), ad.PositionID...),
		TargetType:           typeconv.ToPointer(ad.TargetType),
		Probability:          typeconv.ToPointer(ad.Probability),
		AdParentID:           typeconv.ToPointer(ad.ParentID),
		TemplateID:           typeconv.ToPointer(ad.NewTemplateID),
		NewTemplateName_:     typeconv.ToPointer(ad.NewTemplateName),
		OcpcStatus:           typeconv.ToPointer(ad.OcpcStatus),
		ConversionPrice:      typeconv.ToPointer(float64(ad.ConversionPrice)),
		CampaignDailyBudget:  typeconv.ToPointer(ad.CampaignDailyBudget),
		AdUpdateTime:         typeconv.ToPointer(ad.AdUpdateTime),
		OcpcSecondStart:      typeconv.ToPointer(ad.OcpxSecondStart),
		OcpcGoal:             typeconv.ToPointer(ad.OcpxGoal),
		UserSupportStage:     typeconv.ToPointer(ad.UserSupportStage),
		PutSpeed:             typeconv.ToPointer(ad.PutSpeed),
		AgentID:              typeconv.ToPointer(ad.AgentID),
		IntelligentConvLevel: typeconv.ToPointer(ad.IntelligentConvLevel),
		TrafficSource:        typeconv.ToPointer(ad.TrafficSource),
		ProductName:          typeconv.ToPointer(ad.ProductName),
		ProductUUID:          typeconv.ToPointer(ad.ProductUUID),
		CrowdPaid:            typeconv.ToPointer(ad.TargetInfo.CrowdPaid),
		CommodityLibrary:     typeconv.ToPointer(ad.DPAInfo.CommodityLibrary),
		StrategyID:           typeconv.ToPointer(ad.DPAInfo.StrategyID),
		CategoryID:           typeconv.ToPointer(ad.DPAInfo.CategoryID),
		SubCategoryID:        typeconv.ToPointer(ad.DPAInfo.SubCategoryID),
		ThirdCategoryID:      typeconv.ToPointer(ad.DPAInfo.ThirdCategoryID),
	}
	if ad.DownloadSilent != 0 {
		indexAd.DownloadSilent = typeconv.ToPointer(ad.DownloadSilent == 1)
	}
	if ad.OfficeOnly != 0 {
		o := int32(ad.OfficeOnly)
		indexAd.OfficeOnly = &o
	}
	indexCre := af.adCreativeToCreativeInfo(creativeTemplate)
	return indexAd, indexCre
}

func (af *AdFill) adCreativeToCreativeInfo(c *addb.AdCreative) *plutus_adindex_thrift.CreativeInfo {
	if c == nil {
		return nil
	}
	cre := &plutus_adindex_thrift.CreativeInfo{
		ID:               int64(c.CreativeID),
		Version:          typeconv.ToPointer(c.Version),
		TemplateID:       typeconv.ToPointer(c.TemplateID),
		TemplateName:     typeconv.ToPointer(c.TemplateName),
		NewTemplateName_: typeconv.ToPointer(c.NewTemplateName),
	}
	if c.TemplateID != 0 {
		cre.TemplateID = typeconv.ToPointer(c.TemplateID)
	}
	return cre
}
