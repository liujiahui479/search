package osfilter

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
)

func Test_osFilter_Filter(t *testing.T) {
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
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetBizUser(&modelUser.User{
						DeviceInfo: &modelUser.DeviceInfo{
							PlatformOS: 1,
						},
					})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{Targeting: promotion.Targeting{OSMap: map[int64]struct{}{1: {}}}}}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{Targeting: promotion.Targeting{OSMap: map[int64]struct{}{2: {}}}}}})

					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{Targeting: promotion.Targeting{OSMap: map[int64]struct{}{1: {}}}}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &OsFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
