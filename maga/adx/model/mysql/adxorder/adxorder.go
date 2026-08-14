package adxorder

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type AdxOrder struct {
	ID                int64             `json:"id"`
	DealID            int64             `json:"deal_id"`
	DspID             int64             `json:"dsp_id"`
	CPMLimit          int64             `json:"cpm_limit"`
	RequestDailyLimit int64             `json:"request_limit"`
	Price             int64             `json:"price"`
	Priority          int64             `json:"priority"`
	Type              string            `json:"type"`
	ZoneIDs           []int64           `json:"zone_ids"`
	FreqInterval      int64             `json:"freq_interval"`
	DateBegin         *time.Time        `json:"date_begin"`
	DateEnd           *time.Time        `json:"date_end"`
	Status            int8              `json:"status"`
	Info              *Info             `json:"info"`
	TestUsers         []int64           `json:"test_users"`
	Targeting         *Targeting        `json:"targeting"`
	TrafficCtrl       *TrafficThreshold `json:"traffic_ctrl"`
	Budget            []*Budget         `json:"budget"`
	Extension         *Extension        `json:"extension"`
	ThirdZid          *string           `json:"third_zid"`
	CostType          int64             `json:"cost_type"`
	AIAudit           int64             `json:"ai_audit"`
}

func (a *AdxOrder) IsGloryPD() bool {
	if a.Extension != nil && a.Extension.GetExtensionAdID() != 0 {
		return true
	}
	return false
}

func (a *AdxOrder) GetThirdZID() string {
	if a.ThirdZid == nil {
		return ""
	}
	return typeconv.ToValue(a.ThirdZid)
}

func (a *AdxOrder) GetSaleType() SaleType {
	if a == nil {
		return SaleTypePD
	}
	return SaleType(a.Type)
}

func (a *AdxOrder) GetBidFloor() int64 {
	if a == nil || SaleType(a.Type) != SaleTypeRTB {
		return 0
	}
	return a.GetPrice()
}

func (a *AdxOrder) IsMachineAudit() bool {
	return a.AIAudit == 1
}

func (a *AdxOrder) IsValidSaleType() bool {
	if a == nil {
		return false
	}
	return a.GetSaleType() == SaleTypePDB || a.GetSaleType() == SaleTypePD || a.GetSaleType() == SaleTypeRTB
}

func (a *AdxOrder) IsDeliverSSPFlow(zhiHuDealID int64) bool {
	if a == nil {
		return false
	}
	now := time.Now().Unix()
	if zhiHuDealID == 0 {
		return true
	}
	return a.DealID == zhiHuDealID && a.isSetThirdSupp(now)
}

func (a *AdxOrder) isSetThirdSupp(now int64) bool {
	for _, budget := range a.Budget {
		if len(budget.ThirdSupp) > 0 &&
			budget.StartTime <= now &&
			budget.EndTime >= now {
			return true
		}
	}
	return false
}

func (a *AdxOrder) GetPrice() int64 {
	if a == nil {
		return 0
	}
	return a.Price
}

func (a *AdxOrder) GetAdSchedule() (star int64, end int64) {
	if a == nil {
		return
	}
	if a.DateBegin != nil {
		star = a.DateBegin.Unix()
	}
	if a.DateEnd != nil {
		end = a.DateEnd.Unix()
	}
	return
}

func (a *AdxOrder) GetBudget(flowType string, now time.Time) int64 {
	if a == nil {
		return 0
	}
	detailBudget := a.Info.getDetailBudget(now)
	if detailBudget != nil {
		return typeconv.ToValue(detailBudget)
	}
	if len(a.Budget) == 0 {
		return a.CPMLimit
	}
	for _, b := range a.Budget {
		if b.StartTime <= now.Unix() && b.EndTime >= now.Unix() {
			if flowType == "" {
				return b.Amount
			}
			for _, supp := range b.ThirdSupp {
				if supp.Source == flowType {
					return supp.Amount
				}
			}
		}
	}
	return 0
}

func (a *AdxOrder) GetImagePos() LaunchImagePos {
	orderImagePos := a.Info.getImagePos()
	if orderImagePos != nil {
		return typeconv.ToValue(orderImagePos)
	}
	if a.Priority < PriorityForBrandBoundary {
		return LaunchImagePosAlignTop
	}
	return LaunchImagePosAlignMiddle
}
