package child

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type ChildFilter struct {
	*filter.TelemetryFilter
}

func (c *ChildFilter) InitLogic(name string, config map[string]string) (any, error) {
	c.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	c.TelemetryFilterFunc = c.Filter
	return c, nil
}

func (c *ChildFilter) Filter(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if c.check(ctx, item) {
			result = append(result, item)
		}
	}

	return result, nil
}

func (c *ChildFilter) check(ctx context.Context, item *model.FrameItem) bool {
	parentID := plutusModel.GetIndexAd(ctx, item).GetAdParentID()

	if parentID == 0 {
		return true
	}

	parentAd := plutusModel.GetParentAd(ctx, item)
	if parentAd == nil {
		return false
	}

	if parentAd.BidType != plutusModel.BidTypeOCPM && parentAd.BidType != plutusModel.BidTypeCPM {
		return true
	}

	if parentAd.TargetType != creativedb.TargetTypeAndroid && parentAd.TargetType != creativedb.TargetTypeIOS {
		return true
	}

	for _, creative := range parentAd.Creatives {
		if creative.TemplateName == creativedb.TemplateCardAppFeedVideo {
			return false
		}
	}

	return true
}
