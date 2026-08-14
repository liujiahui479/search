package feedafterfilter

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

const (
	defaultGeneralEcpmThreshold = 0.3
	defaultPinEcpmThreshold     = 0.3
)

type FeedAfterFilter struct {
	GeneralEcpmThreshold float64 `config:"generalEcpmThreshold"`
	PinEcpmThreshold     float64 `config:"pinEcpmThreshold"`
}

func (f *FeedAfterFilter) Load(_ context.Context, name string, config map[string]string) error {
	if f.GeneralEcpmThreshold <= 0 {
		f.GeneralEcpmThreshold = defaultGeneralEcpmThreshold
	}
	if f.PinEcpmThreshold <= 0 {
		f.PinEcpmThreshold = defaultPinEcpmThreshold
	}
	return nil
}

func (f *FeedAfterFilter) ProcessFilter(
	_ context.Context,
	_ *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, frameItem := range items {
		item := zplusItem.ZplusItem3(frameItem)
		if item == nil {
			continue
		}

		if item.GetContent().GetControlType() == 14 {
			result = append(result, frameItem)
			continue
		}

		threshold := f.GeneralEcpmThreshold
		if item.DocID.DocType == content.DocType_Pin {
			threshold = f.PinEcpmThreshold
		}
		if item.GetRanking().OriginEcpm >= threshold {
			result = append(result, frameItem)
		}
	}

	return result, nil
}
