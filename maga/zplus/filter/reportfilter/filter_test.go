package reportfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

func Test_reportFilter_Filter(t *testing.T) {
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
			name: "user not report any industry",
			args: args{
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetMemberId(123)
					user.SetBizUser(&modelUser.User{Pandora: &zplusUser.User{
						HistoryData: &zplusUser.HistoryData{ReportedIndustries: make([]int64, 0)},
					}})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 1)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{IndustryID: 1}}})

					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{IndustryID: 1}}})

				return items
			}(),
			wantErr: assert.NoError,
		}, {
			name: "user not report the industry",
			args: args{
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetMemberId(123)
					user.SetBizUser(&modelUser.User{Pandora: &zplusUser.User{
						HistoryData: &zplusUser.HistoryData{ReportedIndustries: []int64{1}},
					}})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{IndustryID: 1}}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{IndustryID: 2}}})

					return items
				}(),
			},

			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{IndustryID: 2}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &ReportFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
