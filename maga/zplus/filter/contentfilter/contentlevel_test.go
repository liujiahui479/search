package contentfilter

import (
	"context"
	"fmt"
	"testing"

	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func Test_contentLevelFilter_Filter(t *testing.T) {
	type fields struct {
		filterLevels []string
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
			name: "case 1",
			fields: fields{
				filterLevels: []string{"A1"},
			},
			args: args{
				ctx: context.Background(),
				items: func() []*model.FrameItem {
					items := make([]*model.FrameItem, 2)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						DocID: model.FrameUniqueID{DocType: content.DocType_Question, Id: 123},
						Content: &zplusItem.ContentData{
							Level: "A1",
						},
					}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 456},
						Content: &zplusItem.ContentData{
							Level: "A2",
						},
					}})

					return items
				}(),
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 456},
					Content: &zplusItem.ContentData{
						Level: "A2",
					},
				}})

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &ContentLevelFilter{
				FilterLevels: tt.fields.filterLevels,
			}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
