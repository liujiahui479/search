package pluginfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_relationFilter_Filter(t *testing.T) {
	type fields struct {
		unsupportedPCPluginSearch map[string]struct{}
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
			name: "not search zone",
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneTopstory})
					return ctx
				}(),
				items: make([]*model.FrameItem, 3),
			},
			want:    make([]*model.FrameItem, 3),
			wantErr: assert.NoError,
		}, {
			name: "not pc",
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneSearch})
					return ctx
				}(),
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetBizUser(&modelUser.User{
						DeviceInfo: &modelUser.DeviceInfo{
							PlatformOS: modelContext.PlatformTypeDefault,
						},
					})
					return user
				}(),
				items: make([]*model.FrameItem, 3),
			},
			want:    make([]*model.FrameItem, 3),
			wantErr: assert.NoError,
		}, {
			name:   "search and pc",
			fields: fields{unsupportedPCPluginSearch: map[string]struct{}{"2-1-1": {}}},
			args: args{
				requestCtx: func() *model.FrameRequestContext {
					ctx := model.NewFrameRequestContext()
					ctx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneSearch})
					return ctx
				}(),
				user: func() *model.FrameUser {
					user := model.NewFrameUserData()
					user.SetBizUser(&modelUser.User{
						DeviceInfo: &modelUser.DeviceInfo{
							PlatformOS: modelContext.PlatformTypeMacosx,
						},
					})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Creative: &promotion.Creative{ContentPluginRelation: []string{"2-1-1"}}}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Creative: &promotion.Creative{ContentPluginRelation: []string{"abcde"}}}})
					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)
				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Creative: &promotion.Creative{ContentPluginRelation: []string{"abcde"}}}})
				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &PluginTypeFilter{
				PluginTypeBlacklist: tt.fields.unsupportedPCPluginSearch,
			}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
