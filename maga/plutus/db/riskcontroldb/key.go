package riskcontroldb

import "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

const (
	productRiskControlTypeProductID = 0
	productRiskControlTypeZone      = 1
	productRiskSpecificIndustry     = 1
)

type Key struct {
	ItemID   int64
	ItemType model.RiskControlType
}

type dbProductRiskControl struct {
	LimitZoneIDs       string `DB:"limit_zone_ids"`
	LimitAreaIDs       string `DB:"limit_area_ids,optional"`
	IsSpecificIndustry int64  `DB:"is_specific_industry"`
	LimitIndustryIDs   string `DB:"limit_industry_ids,optional"`
	LimitProductUIDs   string `DB:"limit_product_uids,optional"`
	ItemID             int64  `DB:"item_id"`
	Type               int64  `DB:"type"`
	TargetType         string `DB:"target_type,optional"`
	LimitTemplateIDs   string `DB:"limit_template_ids"`
}

type ProductRiskControlCallBack struct {
	zoneForbidProduct         map[int64]map[int64]struct{}
	areaForbidProduct         map[int64]map[int64]struct{}
	specificIndustryProductID map[int64]struct{}
	zoneForbidProductUID      map[int64]map[int64]struct{}
	zoneForbidIndustry        map[int64]map[int64]struct{}
	zoneSupportTargetType     map[int64]map[string]struct{}
	zoneSupportTemplate       map[int64][]int64
}
