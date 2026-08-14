package filler

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"github.com/chenyanchen/db"
	"github.com/google/uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/extra"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type BaseFiller struct {
	extraBuilder    extra.BuilderInterface
	industryTagKV   db.KV[int64, int64]
	bootAdvertisrKV db.KV[string, *model2.BootAdvertisersConfig]
}

func NewBaseFiller(
	extraBuilder extra.BuilderInterface,
	industryTagKV db.KV[int64, int64],
	bootAdvertisrKV db.KV[string, *model2.BootAdvertisersConfig],
) *BaseFiller {
	return &BaseFiller{
		extraBuilder:    extraBuilder,
		industryTagKV:   industryTagKV,
		bootAdvertisrKV: bootAdvertisrKV,
	}
}

func (f *BaseFiller) fillContentCommonInfo(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem,
	baseTrack *track.BaseTrackParam, promotionContent *promotion_deliver.PromotionContent, itemIdx int,
) error {
	sessionID := uuid.New().String()
	bizItem := zplusItem.ZplusItem3(item)

	f.fillLogFieldParams(item, itemIdx, sessionID)

	promotionContent.ContentId = bizItem.Creative.ContentID
	promotionContent.ContentType = f.parseContentType(bizItem.Creative.ContentType)
	promotionContent.GroupId = bizItem.Creative.ContentGroupID
	err := f.handleExtra(ctx, requestCtx, user, item, sessionID, baseTrack, itemIdx, promotionContent)
	if err != nil {
		return err
	}

	promotionContent.IndustryId = bizItem.Promotion.UserIndustryID
	promotionContent.OcpxGoal = bizItem.Promotion.GetOcpxGoal(requestCtx.GetBizContext().ZoneID)
	promotionContent.CostType = int32(bizItem.Promotion.CostType)
	industryTag, _ := f.industryTagKV.Get(ctx, bizItem.Promotion.UserIndustryID)
	promotionContent.ContentTag = promotion_deliver.ContentTag(industryTag)

	promotionContent.QuestionId = bizItem.Creative.QuestionID
	promotionContent.CtId = bizItem.Creative.ID

	promotionContent.Price = bizItem.GetBill().Cost
	if bizItem.GetBusiness().RenderedFields != nil {
		promotionContent.HistoryCtr = bizItem.GetBusiness().RenderedFields.Ctr
	}
	promotionContent.PvId = sessionID
	promotionContent.Ecpm = bizItem.GetRanking().ECPM
	promotionContent.Cvr = bizItem.Prediction.Cvr
	promotionContent.WeightedCoef = bizItem.GetRanking().AlgFactor.WeightCoef
	promotionContent.CostFactor = bizItem.GetRanking().AlgFactor.CostFactor
	promotionContent.AdId = bizItem.Promotion.AdID

	return nil
}

func (f *BaseFiller) fillLogFieldParams(itemData *model.FrameItem, itemIdx int, sessionID string) {
	item := zplusItem.ZplusItem3(itemData)

	item.GetBusiness().DeliverLogInfo.Ark = itemIdx + 1
	item.GetBusiness().DeliverLogInfo.Index = itemIdx
	item.GetBusiness().DeliverLogInfo.SessionID = sessionID
}

func (f *BaseFiller) parseContentType(contentType string) promotion_deliver.PromotionContentType {
	switch contentType {
	case model2.ContentTypePost:
		return promotion_deliver.PromotionContentType_PostPromotionContentType
	case model2.ContentTypeAnswer:
		return promotion_deliver.PromotionContentType_AnswerPromotionContentType
	case model2.ContentTypeZVideo:
		return promotion_deliver.PromotionContentType_ZVideoPromotionContentType
	case model2.ContentTypePin:
		return promotion_deliver.PromotionContentType_PinPromotionContentType
	}

	return promotion_deliver.PromotionContentType_UnKnownPromotionContentType
}

func (f *BaseFiller) handleExtra(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem,
	sessionID string, baseTrack *track.BaseTrackParam, itemIdx int, result *promotion_deliver.PromotionContent,
) error {
	extraInfo, err := f.extraBuilder.BuildExtra(ctx, requestCtx, &extra.BuilderParam{
		RequestCtx:      requestCtx,
		User:            user,
		Item:            item.GetBizItem(),
		BaseTrack:       baseTrack,
		SessionID:       sessionID,
		BootAdvertisrKV: f.bootAdvertisrKV,
		Index:           itemIdx,
	})
	if err != nil {
		return err
	}

	var strExtra string
	if extraInfo != nil {
		extraJsoned, err := json.Marshal(extraInfo)
		if err != nil {
			return err
		}
		strExtra = string(extraJsoned)
		result.EndpointTrack = extraInfo.EndPointTrack
		result.CreativeId = item.GetBizItem().CreativeID
	}
	result.Extra = strExtra
	return nil
}
