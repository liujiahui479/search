package previewrecall

import (
	"context"

	adindex_thrift "git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/addb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/recall"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type RecallPreviewLogic struct {
	*recall.Logger

	AdKV db.KV[int64, *addb.Ad] `inject:"adKV"`
}

func NewRecallPreviewLogic(
	name string,
	config map[string]string,
	adKV db.KV[int64, *addb.Ad],
) *RecallPreviewLogic {
	res := &RecallPreviewLogic{
		Logger: recall.NewLogger(name, config),
		AdKV:   adKV,
	}
	res.LogFunc = res.getList
	return res
}

func (r *RecallPreviewLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.getList
	return r, nil
}

func (r *RecallPreviewLogic) getList(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) ([]*model.FrameItem, error) {
	adPreview := requestCtx.GetBizContext().Preview
	if adPreview == nil {
		return nil, nil
	}

	if item := r.buildItem(ctx, requestCtx, adPreview); item != nil {
		return []*model.FrameItem{item}, nil
	}
	return nil, nil
}

func (r *RecallPreviewLogic) buildItem(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	adPreview *modelContext.Preview,
) *model.FrameItem {
	adInfo, _ := r.AdKV.Get(ctx, adPreview.Adid)
	if adInfo == nil {
		log.Errorf(ctx, "preview rank get ad info is nil, preview: %+v", adPreview)
		return nil
	}

	item := model.NewFrameItemData(requestCtx)
	item.SetBizItem(&modelItem.Item{Pandora: &plutusItem.Item{}})
	plutusModel.SetAdID(ctx, item, adPreview.Adid)
	plutusModel.SetCreativeID(ctx, item, adPreview.CreativeID)
	plutusModel.SetUserID(ctx, item, adInfo.UserID)
	plutusModel.SetCampaignID(ctx, item, adInfo.CampaignID)
	plutusModel.SetBidType(ctx, item, adInfo.BidType)
	plutusModel.SetOcpcStatus(ctx, item, adInfo.OcpcStatus)
	plutusModel.SetBidPrice(ctx, item, 0)
	plutusModel.SetIndexAd(ctx, item, &adindex_thrift.Ad{
		AdID:             int32(adPreview.Adid),
		ProductID:        adPreview.ProductID,
		CampaignID:       int32(adInfo.CampaignID),
		UserID:           int32(adInfo.UserID),
		BidType:          int32(adInfo.BidType),
		IndustryID:       adInfo.IndustryID,
		TargetType:       &adInfo.TargetType,
		TemplateName:     adPreview.TemplateName,
		NewTemplateName_: &adPreview.NewTemplateName,
		CommodityLibrary: &adPreview.CommodityLibrary,
		ProductUUID:      &adInfo.ProductUUID,
	})
	plutusModel.SetIndexCreative(ctx, item, &adindex_thrift.CreativeInfo{
		ID:               adPreview.CreativeID,
		NewTemplateName_: &adPreview.NewTemplateName,
		TemplateName:     &adPreview.TemplateName,
	})
	return item
}
