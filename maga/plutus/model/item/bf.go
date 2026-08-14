package item

import "github.com/spf13/cast"

type BudgetFactor struct {
	FinalBf                    float32 `json:"f_bf"`
	CmstBf                     float32 `json:"c_bf"`
	WholeCmstBf                float32 `json:"wc_bf"`
	InnerCmstBf                float32 `json:"ic_bf"`
	OuterCmstBf                float32 `json:"oc_bf"`
	CostAdvvBf                 float32 `json:"cost_advv_bf"`
	RoiBf                      float32 `json:"r_bf"`
	Click2requestBf            float32 `json:"c2r_bf"`
	CmstBFType                 int8    `json:"cbf_type"`
	ItemExpGroup               int8    `json:"exp_group"`
	IsItemLeagueEffectExpGroup bool    `json:"league_exp"`
	CmstDeepBf                 float32 `json:"c_deep_bf"`
	WholeCmstDeepBf            float32 `json:"wc_deep_bf"`
	FinalDeepBf2               float32 `json:"f_deep_bf"`
}

func (b BudgetFactor) FillAlgFactors(algFactors map[string]string) {
	algFactors["f_bf"] = cast.ToString(b.FinalBf)
	algFactors["c_bf"] = cast.ToString(b.CmstBf)
	algFactors["w_bf"] = cast.ToString(b.WholeCmstBf)
	algFactors["ic_bf"] = cast.ToString(b.InnerCmstBf)
	algFactors["oc_bf"] = cast.ToString(b.OuterCmstBf)
	algFactors["cost_advv_bf"] = cast.ToString(b.CostAdvvBf)
	algFactors["r_bf"] = cast.ToString(b.RoiBf)
	algFactors["c2r_bf"] = cast.ToString(b.Click2requestBf)
	algFactors["cbf_type"] = cast.ToString(b.CmstBFType)
	algFactors["exp_group"] = cast.ToString(b.ItemExpGroup)
	algFactors["league_exp"] = cast.ToString(b.IsItemLeagueEffectExpGroup)
	algFactors["c_deep_bf"] = cast.ToString(b.CmstDeepBf)
	algFactors["w_deep_bf"] = cast.ToString(b.WholeCmstDeepBf)
	algFactors["f_deep_bf"] = cast.ToString(b.FinalDeepBf2)
}
