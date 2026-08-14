package locationfilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_locationFilter_Filter(t *testing.T) {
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
						Area:     "110000",
						LiveArea: "220000",
					})
					return user
				}(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{AreaTarget: promotion.AreaTarget{
						Area:     map[string]struct{}{"110000": {}},
						LiveArea: map[string]struct{}{"220000": {}},
					}}}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{AreaTarget: promotion.AreaTarget{
						Area:     map[string]struct{}{"330000": {}},
						LiveArea: map[string]struct{}{"440000": {}},
					}}}})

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
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{AreaTarget: promotion.AreaTarget{
					Area:     map[string]struct{}{"110000": {}},
					LiveArea: map[string]struct{}{"220000": {}},
				}}}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &LocationFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
