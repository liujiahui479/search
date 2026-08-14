package timefilter

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_promotionRangeFilter_Filter(t *testing.T) {
	now := time.Now().Unix()
	lastSecond := now - 1
	last2Second := now - 2

	type args struct {
		ctx        context.Context
		requestCtx *model.FrameRequestContext
		user       *model.FrameUser
		items      []*model.FrameItem
	}
	tests := []struct {
		name    string
		args    args
		want    []*model.FrameItem
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "case 1",
			args: args{items: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 4)

				for i := range items {
					item := model.NewFrameBizItemRow()
					item.SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{StartTime: last2Second + int64(i), EndTime: last2Second + int64(i) + 1}}})
					items[i] = item
				}

				return items
			}()},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 2)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{StartTime: lastSecond, EndTime: now}}})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{StartTime: now, EndTime: now + 1}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &PromotionRangeFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
