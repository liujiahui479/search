package bidfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter/condition"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_minPriceFilter_Filter(t *testing.T) {
	type fields struct {
		checker condition.Checker
		min     float64
	}
	type args struct {
		ctx        context.Context
		requestCtx *model.FrameRequestContext
		user       *model.FrameUser
		items      []*model.FrameItem
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*model.FrameItem
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "no need filter",
			fields: fields{
				checker: condition.Not(condition.True()),
			},
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneSearch})
					return ctx
				}(),
				user: model.NewFrameUserData(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)
					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{}})
					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 2)
				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{}})
				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{}})
				return items
			}(),
			wantErr: assert.NoError,
		}, {
			name: "need filter",
			fields: fields{
				checker: condition.True(),
				min:     100,
			},
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneTopstory})
					return ctx
				}(),
				user: model.NewFrameUserData(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 4)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{
						Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{BidPrice: 100}},
					})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{
						Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{BidPrice: 99}},
					})

					items[2] = model.NewFrameBizItemRow()
					items[2].SetBizItem(&modelItem.Item{
						Pandora: &zplusItem.Item{
							Promotion: &promotion.Promotion{BidPrice: 100, IsBoot: true},
							Ranking: &zplusItem.RankingData{
								AlgFactor: &zplusItem.AlgFactor{BootFactor: 1.1},
							},
						},
					})

					items[3] = model.NewFrameBizItemRow()
					items[3].SetBizItem(&modelItem.Item{
						Pandora: &zplusItem.Item{
							Promotion: &promotion.Promotion{BidPrice: 100, IsBoot: true},
							Ranking: &zplusItem.RankingData{
								AlgFactor: &zplusItem.AlgFactor{BootFactor: 0.9},
							},
						},
					})

					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 2)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{
					Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{BidPrice: 100}},
				})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{
					Pandora: &zplusItem.Item{
						Promotion: &promotion.Promotion{BidPrice: 100, IsBoot: true},
						Ranking: &zplusItem.RankingData{
							AlgFactor: &zplusItem.AlgFactor{BootFactor: 1.1},
						},
					},
				})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &MinPriceFilter{
				checker: tt.fields.checker,
				Min:     tt.fields.min,
			}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
