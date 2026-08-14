package contentfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_uniqContentFilter_Filter(t *testing.T) {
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
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneTopstory})
					return ctx
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 0)

					for i := 0; i < 4; i++ {
						item := model.NewFrameBizItemRow()
						item.SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{

							Creative:  &promotion.Creative{ContentID: int64(i) / 2},
							Promotion: &promotion.Promotion{BidPrice: float64(i)},
						}})
						items = append(items, item)
					}
					return items
				}(),
			},

			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 2)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Creative: &promotion.Creative{ContentID: 0}, Promotion: &promotion.Promotion{BidPrice: 1}}})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Creative: &promotion.Creative{ContentID: 1}, Promotion: &promotion.Promotion{BidPrice: 3}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &SameContentByBidFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
