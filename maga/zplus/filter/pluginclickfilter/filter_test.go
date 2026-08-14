package pluginclickfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

func Test_pluginClickFilter_Filter(t *testing.T) {
	type fields struct {
		advertisers []int64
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
			fields: fields{advertisers: []int64{1, 2}},
			args: args{
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetMemberId(1)
					user.SetBizUser(&modelUser.User{Pandora: &zplusUser.User{
						HistoryData: &zplusUser.HistoryData{ClickedAdvertisers: []int64{2}},
					}})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 3)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{UserID: 1})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{UserID: 2})

					items[2] = model.NewFrameBizItemRow()
					items[2].SetBizItem(&modelItem.Item{UserID: 3})

					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 2)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{UserID: 1})

				items[1] = model.NewFrameBizItemRow()
				items[1].SetBizItem(&modelItem.Item{UserID: 3})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &PluginClickFilter{
				advertisers: tt.fields.advertisers,
			}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
