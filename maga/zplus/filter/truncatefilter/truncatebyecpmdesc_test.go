package truncatefilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func Test_truncateByEcpmDesc_Filter(t *testing.T) {
	type fields struct {
		limit int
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
			name:   "case 1",
			fields: fields{limit: 2},
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{
						Pandora: &zplusContext.Context{},
						ZoneID:  zone.AdZoneTopstory,
					})
					return ctx
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 0)

					for i := 0; i < 6; i++ {
						item := model.NewFrameBizItemRow()
						item.SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
							Ranking:  &zplusItem.RankingData{ECPM: float64(i)},
							Business: &zplusItem.BusinessData{},
						}})
						items = append(items, item)
					}

					platTreeItems := make([]*model.FrameItem, 1)
					platTreeItems[0] = model.NewFrameBizItemRow()
					platTreeItems[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						Ranking:  &zplusItem.RankingData{ECPM: float64(1)},
						Business: &zplusItem.BusinessData{IsPlantTree: true},
					}})

					return append(items, platTreeItems...)
				}(),
			},

			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 3)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					Ranking:  &zplusItem.RankingData{ECPM: float64(1)},
					Business: &zplusItem.BusinessData{IsPlantTree: true},
				}})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Business: &zplusItem.BusinessData{}, Ranking: &zplusItem.RankingData{ECPM: float64(5)}}})

				items[2] = model.NewFrameBizItemRow()
				items[2].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Business: &zplusItem.BusinessData{}, Ranking: &zplusItem.RankingData{ECPM: float64(4)}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &TruncateByEcpmDescFilter{Max: tt.fields.limit}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
