package contentleveldb

import (
	"context"
	"fmt"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/chenyanchen/db/mocks"
	"github.com/stretchr/testify/assert"
)

func Test_fromContentTagKV_Get(t *testing.T) {
	type fields struct {
		contentTagKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]
	}
	type args struct {
		ctx context.Context
		ids []model.FrameUniqueID
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    map[model.FrameUniqueID]string
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "get content level",
			fields: fields{
				contentTagKV: mocks.MockBatchKVStore[model.FrameUniqueID, *tag_core.ObjectProfile]{
					GetFunc: func(ctx context.Context, ids []model.FrameUniqueID) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
						return map[model.FrameUniqueID]*tag_core.ObjectProfile{
							{DocType: content.DocType_Article, Id: 123}: {
								Tags: map[string]*tag_core.Tags{
									tagCoreContentLevel: {
										TagItems: []*tag_core.TagItem{{TagValueInfos: []*tag_core.TagValueInfo{{TagValue: "A1"}}}},
									},
								},
							},
						}, nil
					},
				},
			},
			args: args{
				ctx: context.Background(),
				ids: []model.FrameUniqueID{{DocType: content.DocType_Article, Id: 123}},
			},
			want: map[model.FrameUniqueID]string{
				{DocType: content.DocType_Article, Id: 123}: "A1",
			},
			wantErr: assert.NoError,
		}, {
			name: "ContentTagBatchKV error",
			fields: fields{
				contentTagKV: mocks.MockBatchKVStore[model.FrameUniqueID, *tag_core.ObjectProfile]{
					GetFunc: func(ctx context.Context, ids []model.FrameUniqueID) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
						return nil, fmt.Errorf("test error")
					},
				},
			},
			args: args{
				ctx: context.Background(),
				ids: []model.FrameUniqueID{{DocType: content.DocType_Article, Id: 123}},
			},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewFromContentTag(tt.fields.contentTagKV)
			got, err := s.Get(tt.args.ctx, tt.args.ids)
			if !tt.wantErr(t, err, fmt.Sprintf("Get(%v, %v)", tt.args.ctx, tt.args.ids)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Get(%v, %v)", tt.args.ctx, tt.args.ids)
		})
	}
}
