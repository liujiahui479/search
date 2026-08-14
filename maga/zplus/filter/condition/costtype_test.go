package condition

import (
	"testing"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func Test_costTypeChecker_NeedFilter(t *testing.T) {
	type fields struct {
		costType []int8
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
			fields: fields{costType: []int8{promotion.CostTypeCPC, promotion.CostTypeCPM}},
			args: args{
				ctx:  &modelContext.Context{ZoneID: zone.AdZoneTopstory},
				item: &modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{CostType: promotion.CostTypeCPC}}},
			},
			want: true,
		}, {
			name:   "false",
			fields: fields{costType: []int8{promotion.CostTypeCPC, promotion.CostTypeCPM}},
			args: args{
				ctx:  &modelContext.Context{ZoneID: zone.AdZoneTopstory},
				item: &modelItem.Item{Pandora: &zplusItem.Item{Promotion: &promotion.Promotion{CostType: promotion.CostTypeNobid}}},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCostTypeChecker(tt.fields.costType...)
			if got := c.NeedFilter(tt.args.ctx, tt.args.user, tt.args.item); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}
