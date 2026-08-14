package item

const (
	defaultBudgetFactorVal = 1.0
)

type BfFactor struct {
	BfExpType      int8    `json:"bf_exp_type,omitempty"`
	BfExpGroupID   int8    `json:"bf_exp_id,omitempty"`
	OcpcBf         float32 `json:"ocpc_bf,omitempty"`
	EcpcBf         float32 `json:"ecpc_bf,omitempty"`
	ResurgenceBf   float32 `json:"resurgence_bf,omitempty"`
	CvrPcocBf      float32 `json:"cvr_pcoc_bf,omitempty"`
	BootBf         float32 `json:"boot_bf,omitempty"`
	RayBoostWeight float32 `json:"ray_boost_weight,omitempty"`
	RayCostWeight  float32 `json:"ray_cost_weight,omitempty"`
	FinalBf        float32 `json:"final_bf,omitempty"`
}

func NewBfFactor() *BfFactor {
	return &BfFactor{
		OcpcBf:         defaultBudgetFactorVal,
		EcpcBf:         defaultBudgetFactorVal,
		ResurgenceBf:   defaultBudgetFactorVal,
		CvrPcocBf:      defaultBudgetFactorVal,
		BootBf:         defaultBudgetFactorVal,
		RayBoostWeight: defaultBudgetFactorVal,
		RayCostWeight:  defaultBudgetFactorVal,
		FinalBf:        defaultBudgetFactorVal,
	}
}
