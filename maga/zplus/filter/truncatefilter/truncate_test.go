package truncatefilter

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func Test_truncateFilter_Filter(t *testing.T) {
	type fields struct {
		max int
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
			fields:  fields{max: 2},
			args:    args{items: []*model.FrameItem{{}, {}, {}}},
			want:    []*model.FrameItem{{}, {}},
			wantErr: assert.NoError,
		}, {
			fields:  fields{max: 2},
			args:    args{items: []*model.FrameItem{{}}},
			want:    []*model.FrameItem{{}},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &TruncateFilter{
				Max: tt.fields.max,
			}
			got, err := f.Filter(tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
			if !tt.wantErr(t, err, fmt.Sprintf("Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Filter(%v, %v, %v, %v)", tt.args.ctx, tt.args.requestCtx, tt.args.user, tt.args.items)
		})
	}
}
