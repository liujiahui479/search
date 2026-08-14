package timefilter

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_scheduleFilter_Filter(t *testing.T) {
	now := time.Now()
	lastHour := now.Add(-time.Hour)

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
			args: args{
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 3)

					for i := range items {
						item := model.NewFrameBizItemRow()
						item.SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{
							Targeting: promotion.Targeting{TimeMap: map[int64]struct{}{WeekdayToInt64(now.Weekday())*100 + int64(lastHour.Hour()) + int64(i): {}}},
						}}})
						items[i] = item
					}

					return items
				}(),
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{Pandora: &zplusContext.Context{}})
					return ctx
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{
					Targeting: promotion.Targeting{TimeMap: map[int64]struct{}{WeekdayToInt64(now.Weekday())*100 + int64(now.Hour()): {}}},
				}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &ScheduleFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
