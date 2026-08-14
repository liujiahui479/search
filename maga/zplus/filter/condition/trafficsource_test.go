package condition

import (
	"testing"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_trafficSourceChecker_NeedFilter(t *testing.T) {
	type fields struct {
		trafficSource []int8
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
			fields: fields{trafficSource: []int8{promotion.TrafficSourceOutSite}},
			args: args{
				item: &modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{TrafficSource: promotion.TrafficSourceOutSite}}},
			},
			want: true,
		}, {
			name:   "false",
			fields: fields{trafficSource: []int8{promotion.TrafficSourceOutSite}},
			args:   args{item: &modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{TrafficSource: promotion.TrafficSourceInSite}}}},
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewTrafficSourceChecker(tt.fields.trafficSource...)
			if got := c.NeedFilter(tt.args.ctx, tt.args.user, tt.args.item); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}
