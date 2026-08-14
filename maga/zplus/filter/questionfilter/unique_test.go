package questionfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_uniqueFilter_Filter(t *testing.T) {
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
					items := make([]*model.FrameItem, 6)
					for i := range items {
						items[i] = model.NewFrameBizItemRow()
						bizItem := &modelItem.Item{Pandora: &zplusItem.Item{
							Creative: &promotion.Creative{QuestionID: int64(i / 2)},
							Ranking: &zplusItem.RankingData{
								ECPM: float64(i),
							},
						}}
						items[i].SetBizItem(bizItem)
					}
					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 4)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					Creative: &promotion.Creative{QuestionID: 0},
					Ranking: &zplusItem.RankingData{
						ECPM: float64(1),
					},
				}})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					Creative: &promotion.Creative{QuestionID: 0},
					Ranking: &zplusItem.RankingData{
						ECPM: float64(0),
					},
				}})

				items[2] = model.NewFrameBizItemRow()
				items[2].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					Creative: &promotion.Creative{QuestionID: 1},
					Ranking: &zplusItem.RankingData{
						ECPM: float64(3),
					},
				}})

				items[3] = model.NewFrameBizItemRow()
				items[3].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					Creative: &promotion.Creative{QuestionID: 2},
					Ranking: &zplusItem.RankingData{
						ECPM: float64(5),
					},
				}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &UniqueFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
