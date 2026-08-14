package advertiserfilter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func TestAdvertiserFilter_Filter(t *testing.T) {

	ctx := context.Background()

	items := make([]*model.FrameItem, 2)

	for i := 0; i < 2; i++ {
		items[i] = model.NewFrameBizItemRow()
	}

	items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{AdvertiserID: 1}}})
	items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{AdvertiserID: 2}}})

	f := &AdvertiserFilter{
		Advertisers: []int64{2},
	}

	tests := []struct {
		name          string
		expectedItems int
	}{
		{
			name:          "FilterOutEduAdvertisers",
			expectedItems: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			result, err := f.Filter(ctx, nil, nil, items)

			assert.NoError(t, err)
			assert.Len(t, result, tc.expectedItems)

		})
	}
}
