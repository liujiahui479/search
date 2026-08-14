package deliverx

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	deliverxCreative "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/deliverxdb/creative"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type DeliverXCreativeFetcher struct {
	DeliverXCreativeKV db.KV[deliverxCreative.Key, []*deliverxCreative.Value] `inject:"DeliverXCreativeKV"`
	IndexDB            *indexdb.IndexLoader                                   `inject:"IndexDB"`
}

func (f *DeliverXCreativeFetcher) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	if bizContext.Internal == nil {
		bizContext.Internal = &zplusContext.InternalData{}
	}

	values, err := f.DeliverXCreativeKV.Get(ctx, deliverxCreative.Key{
		ZoneID:   int(requestCtx.GetBizContext().ZoneID),
		MemberID: user.MemberId(),
	})
	if err != nil {
		return fmt.Errorf("get deliverx creative: %w", err)
	}

	creativeTime := make(map[int64]int64, len(values))
	contentTime := make(map[model.FrameUniqueID]int64, len(values))
	productTime := make(map[int64]int64, len(values))

	for _, value := range values {
		if value == nil || value.ActionTime <= 0 {
			continue
		}
		if value.CreativeID > 0 && value.ActionTime > creativeTime[value.CreativeID] {
			creativeTime[value.CreativeID] = value.ActionTime
		}
		if value.ContentID > 0 && value.ContentType != 0 {
			contentID := model.FrameUniqueID{Id: value.ContentID, DocType: value.ContentType}
			if value.ActionTime > contentTime[contentID] {
				contentTime[contentID] = value.ActionTime
			}
		}
		productID := f.getProductID(ctx, value.CreativeID)
		if productID > 0 && value.ActionTime > productTime[productID] {
			productTime[productID] = value.ActionTime
		}
	}

	bizContext.Internal.DeliverXCreatives = values
	bizContext.Internal.DeliverXCreativeTime = creativeTime
	bizContext.Internal.DeliverXContentTime = contentTime
	bizContext.Internal.DeliverXProductTime = productTime
	return nil
}

func (f *DeliverXCreativeFetcher) getProductID(ctx context.Context, creativeID int64) int64 {
	if creativeID <= 0 && f.IndexDB == nil {
		return 0
	}
	cpData := f.IndexDB.GetCreative(creativeID)
	if cpData == nil || cpData.Promotion() == nil {
		return 0
	}
	return cpData.Promotion().UserIndustryID
}
