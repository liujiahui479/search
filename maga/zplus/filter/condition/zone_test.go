package condition

import (
	"testing"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

func Test_zoneChecker_NeedFilter(t *testing.T) {
	type fields struct {
		zoneID []int64
	}
	type args struct {
		ctx  *modelContext.Context
		user *modelUser.User
		item *modelItem.Item
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   bool
	}{
		{
			name:   "true",
			fields: fields{zoneID: []int64{zone.AdZoneTopstory}},
			args:   args{ctx: &modelContext.Context{ZoneID: zone.AdZoneTopstory}},
			want:   true,
		}, {
			name:   "false",
			fields: fields{zoneID: []int64{zone.AdZoneTopstory}},
			args:   args{ctx: &modelContext.Context{ZoneID: zone.AdZoneBrand}},
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewZoneChecker(tt.fields.zoneID...)
			if got := c.NeedFilter(tt.args.ctx, tt.args.user, tt.args.item); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}
