package recalltypefilter

import (
	"context"
	"fmt"
	"testing"

	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func Test_uniqRecallTypeFilter_Filter(t *testing.T) {
	type args struct {
		ctx        context.Context
		requestCtx *model.FrameRequestContext
		user       *model.FrameUser
		items      []*model.FrameItem
	}
	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{})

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
					items := make([]*model.FrameItem, 3)

					items[0] = model.NewFrameBizItemRow()
					items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 123},
						Recall: &zplusItem.RecallSet{
							Types: []zplusItem.RecallType{zplusItem.RecalltypeAccurate},
						},
					}})

					items[1] = model.NewFrameBizItemRow()
					items[1].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 123},
						Recall: &zplusItem.RecallSet{
							Types: []zplusItem.RecallType{zplusItem.RecalltypeArticleemb},
						},
					}})

					items[2] = model.NewFrameBizItemRow()
					items[2].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
						DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 123},
						Recall: &zplusItem.RecallSet{
							Types: []zplusItem.RecallType{zplusItem.RecalltypePhrase},
						},
					}})

					return items
				}(),
				requestCtx: reqCtx,
			},
			want: func() []*model.FrameItem {
				items := make([]*model.FrameItem, 1)

				items[0] = model.NewFrameBizItemRow()
				items[0].SetBizItem(&modelItem.Item{Pandora: &zplusItem.Item{
					DocID: model.FrameUniqueID{DocType: content.DocType_Article, Id: 123},
					Recall: &zplusItem.RecallSet{
						Types: []zplusItem.RecallType{zplusItem.RecalltypeAccurate, zplusItem.RecalltypeArticleemb, zplusItem.RecalltypePhrase},
					},
				}})
				items[0].GetCommonItem().SetRecallIndex(int(zplusItem.RecalltypeArticleemb))

				return items
			}(),
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &UniqRecallTypeFilter{}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
