package riskcontroldb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	riskControl *ProductRiskControlCallBack
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.riskControl, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new risk control DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key Key) (any, error) {
	if m.riskControl == nil {
		return nil, fmt.Errorf("risk control not found: %v", key)
	}

	switch key.ItemType {
	case model.RiskControlProductID:
		return m.riskControl.zoneForbidProduct[key.ItemID], nil
	case model.RiskControlAreaID:
		return m.riskControl.areaForbidProduct[key.ItemID], nil
	case model.RiskControlIndustry:
		_, ok := m.riskControl.specificIndustryProductID[key.ItemID]
		return ok, nil
	case model.RiskControlZoneProductUID:
		return m.riskControl.zoneForbidProductUID[key.ItemID], nil
	case model.RiskControlZoneIndustry:
		return m.riskControl.zoneForbidIndustry[key.ItemID], nil
	case model.RiskControlZoneTemplate:
		return m.riskControl.zoneSupportTemplate[key.ItemID], nil
	case model.RiskControlZoneTarget:
		return m.riskControl.zoneSupportTargetType[key.ItemID], nil
	default:
		return nil, fmt.Errorf("risk control not found: %v", key)
	}
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ any) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		riskControl, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load risk control error: %v", err)
			continue
		}
		m.riskControl = riskControl
	}
}

func (m *MysqlKV) load(ctx context.Context) (*ProductRiskControlCallBack, error) {

	n := m.getCount(ctx)
	prcs := &ProductRiskControlCallBack{
		zoneForbidProduct:         make(map[int64]map[int64]struct{}, n),
		areaForbidProduct:         make(map[int64]map[int64]struct{}, n),
		specificIndustryProductID: make(map[int64]struct{}, n),
		zoneForbidProductUID:      make(map[int64]map[int64]struct{}, n),
		zoneForbidIndustry:        make(map[int64]map[int64]struct{}, n),
		zoneSupportTargetType:     make(map[int64]map[string]struct{}, n),
		zoneSupportTemplate:       make(map[int64][]int64, n),
	}

	rows, err := m.DB.QueryContext(ctx, `select limit_zone_ids,limit_area_ids,is_specific_industry,limit_industry_ids,limit_product_uids,item_id,type,target_type,limit_template_ids from product_risk_control  where status=0`)
	if err != nil {
		return nil, fmt.Errorf("execute risk control sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query risk control error: %w", err)
	}

	for rows.Next() {
		dprc := &dbProductRiskControl{}
		if err = rows.Scan(&dprc.LimitZoneIDs, &dprc.LimitAreaIDs, &dprc.IsSpecificIndustry, &dprc.LimitIndustryIDs, &dprc.LimitProductUIDs, &dprc.ItemID, &dprc.Type, &dprc.TargetType, &dprc.LimitTemplateIDs); err != nil {
			return nil, fmt.Errorf("scan risk control error: %w", err)
		}
		switch dprc.Type {
		case productRiskControlTypeProductID:
			m.parseForProductID(ctx, dprc, prcs)
		case productRiskControlTypeZone:
			m.parseForZoneID(ctx, dprc, prcs)
		}
	}

	return prcs, nil
}

func (m *MysqlKV) getCount(ctx context.Context) (max int64) {
	row := m.DB.QueryRowContext(ctx, `select count(1) from product_risk_control`)
	if err := row.Scan(&max); err == nil {
		return
	}
	return 0
}

func (m *MysqlKV) parseForProductID(ctx context.Context, data *dbProductRiskControl, prccb *ProductRiskControlCallBack) {
	if data.LimitZoneIDs != "" {
		prccb.addZoneForbidProduct(ctx, data.ItemID, data.LimitZoneIDs)
	}
	if data.LimitAreaIDs != "" {
		prccb.addAreaForbidProduct(ctx, data.ItemID, data.LimitAreaIDs)
	}
	if data.IsSpecificIndustry == productRiskSpecificIndustry {
		prccb.addSpecificIndustry(data.ItemID)
	}
}

func (m *MysqlKV) parseForZoneID(ctx context.Context, data *dbProductRiskControl, prccb *ProductRiskControlCallBack) {
	if data.LimitProductUIDs != "" {
		prccb.addProductUIDForbidZone(ctx, data.ItemID, data.LimitProductUIDs)
	}
	if data.LimitIndustryIDs != "" {
		prccb.addIndustryForbidZone(ctx, data.ItemID, data.LimitIndustryIDs)
	}
	if data.TargetType != "" {
		prccb.addTargetTypeSupportZone(ctx, data.ItemID, data.TargetType)
	}
	if data.LimitTemplateIDs != "" {
		prccb.addTemplateSupportZone(ctx, data.ItemID, data.LimitTemplateIDs)
	}
}

func (prccb *ProductRiskControlCallBack) addZoneForbidProduct(ctx context.Context, productID int64, limitZoneIDs string) {
	var zones []int64
	if e := json.Unmarshal([]byte(limitZoneIDs), &zones); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add zone forbid product [%s]%s", limitZoneIDs, e.Error())
		return
	}
	for _, zone := range zones {
		if productIDs, in := prccb.zoneForbidProduct[zone]; in {
			productIDs[productID] = struct{}{}
		} else {
			prccb.zoneForbidProduct[zone] = map[int64]struct{}{productID: {}}
		}
	}
}

func (prccb *ProductRiskControlCallBack) addAreaForbidProduct(ctx context.Context, productID int64, limitAreaIDs string) {
	var areas []int64
	if e := json.Unmarshal([]byte(limitAreaIDs), &areas); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add area forbid product [%s]%s", limitAreaIDs, e.Error())
		return
	}

	for _, area := range areas {
		if productIDs, in := prccb.areaForbidProduct[area]; in {
			productIDs[productID] = struct{}{}
		} else {
			prccb.areaForbidProduct[area] = map[int64]struct{}{productID: {}}
		}
	}
}

func (prccb *ProductRiskControlCallBack) addSpecificIndustry(productID int64) {
	prccb.specificIndustryProductID[productID] = struct{}{}
}

func (prccb *ProductRiskControlCallBack) addProductUIDForbidZone(ctx context.Context, zoneID int64, limitProductUIDs string) {
	var uids []int64
	if e := json.Unmarshal([]byte(limitProductUIDs), &uids); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add product uid forbid zone [%s]%s", limitProductUIDs, e.Error())
		return
	}
	if len(uids) == 0 {
		return
	}
	if value, in := prccb.zoneForbidProductUID[zoneID]; in && value != nil {
		for _, uid := range uids {
			value[uid] = struct{}{}
		}
	} else {
		uidMap := make(map[int64]struct{}, len(uids))
		for _, uid := range uids {
			uidMap[uid] = struct{}{}
		}
		prccb.zoneForbidProductUID[zoneID] = uidMap
	}
}

func (prccb *ProductRiskControlCallBack) addIndustryForbidZone(ctx context.Context, zoneID int64, limitIndustryIDs string) {
	var industries []int64
	if e := json.Unmarshal([]byte(limitIndustryIDs), &industries); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add indutry forbid zone [%s]%s", limitIndustryIDs, e.Error())
		return
	}
	if len(industries) == 0 {
		return
	}
	if value, in := prccb.zoneForbidIndustry[zoneID]; in && value != nil {
		for _, industry := range industries {
			value[industry] = struct{}{}
		}
	} else {
		industryMap := make(map[int64]struct{}, len(industries))
		for _, industry := range industries {
			industryMap[industry] = struct{}{}
		}
		prccb.zoneForbidIndustry[zoneID] = industryMap
	}
}

func (prccb *ProductRiskControlCallBack) addTargetTypeSupportZone(ctx context.Context, zoneID int64, limitTargetType string) {
	var targetTypes []string
	if e := json.Unmarshal([]byte(limitTargetType), &targetTypes); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add target type forbid zone [%s]%s", limitTargetType, e.Error())
		return
	}
	if len(targetTypes) == 0 {
		return
	}
	value := prccb.zoneSupportTargetType[zoneID]
	if value == nil {
		value = make(map[string]struct{}, len(targetTypes))
	}
	for _, tt := range targetTypes {
		value[tt] = struct{}{}
	}
	prccb.zoneSupportTargetType[zoneID] = value
}

func (prccb *ProductRiskControlCallBack) addTemplateSupportZone(ctx context.Context, zoneID int64, limitTemplateIDs string) {
	var templates []int64
	if e := json.Unmarshal([]byte(limitTemplateIDs), &templates); e != nil {
		log.Errorf(ctx, "darwin parse product_risk_control add template forbid zone [%s]%s", limitTemplateIDs, e.Error())
		return
	}
	if len(templates) == 0 {
		return
	}
	value := prccb.zoneSupportTemplate[zoneID]
	if value == nil {
		value = make([]int64, 0, len(templates))
	}
	value = append(value, templates...)
	prccb.zoneSupportTemplate[zoneID] = value
}
