package adxctradjdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB   *sql.DB `inject:"db"`
	data []*AdxCtrAdjustRule
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx ctr adjust rule DB error: %w", err)
	}
	m.data = data
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) GetAll() []*AdxCtrAdjustRule {
	return m.data
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx ctr adjust rule error: %s", err)
			continue
		}
		m.data = result
	}
}

func (m *MysqlKV) load(ctx context.Context) ([]*AdxCtrAdjustRule, error) {
	query := `SELECT id, rule_type, content_position_types, in_site_content_zone_ids, league_channel_ids,
		app_packages, os_types, customer_types, brand_ids,
		effect_customers, ssp_media_customers,
		effective_start_date, effective_end_date, effective_start_time, effective_end_time,
		region_province_ids, region_city_ids, probability, params_json, max_app_version
		FROM adx_ctr_adjust_rule WHERE enabled = 1`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query adx ctr adjust rule error: %w", err)
	}
	defer rows.Close()

	var data []*AdxCtrAdjustRule
	for rows.Next() {
		item := &AdxCtrAdjustRule{}
		var (
			contentPositionTypes, inSiteContentZoneIds    sql.NullString
			leagueChannelIds                              sql.NullString
			appPackages, osTypes, customerTypes, brandIds sql.NullString
			effectCustomers, sspMediaCustomers            sql.NullString
			paramsJson, maxAppVersion                     sql.NullString
			regionProvinceIds, regionCityIds              sql.NullString
		)
		err = rows.Scan(
			&item.ID, &item.RuleType,
			&contentPositionTypes, &inSiteContentZoneIds, &leagueChannelIds,
			&appPackages, &osTypes, &customerTypes, &brandIds,
			&effectCustomers, &sspMediaCustomers,
			&item.EffectiveStartDate, &item.EffectiveEndDate,
			&item.EffectiveStartTime, &item.EffectiveEndTime,
			&regionProvinceIds, &regionCityIds,
			&item.Probability, &paramsJson, &maxAppVersion,
		)
		if err != nil {
			return nil, fmt.Errorf("scan adx ctr adjust rule error: %w", err)
		}
		unmarshalInt64Slice(contentPositionTypes, &item.ContentPositionTypes)
		unmarshalInt64Slice(inSiteContentZoneIds, &item.InSiteContentZoneIds)
		unmarshalInt64Slice(leagueChannelIds, &item.LeagueChannelIds)
		unmarshalInt64Slice(appPackages, &item.AppPackages)
		unmarshalInt64Slice(osTypes, &item.OsTypes)
		unmarshalInt64Slice(customerTypes, &item.CustomerTypes)
		unmarshalStringSlice(brandIds, &item.BrandIds)
		unmarshalJSON(effectCustomers, &item.EffectCustomers)
		unmarshalJSON(sspMediaCustomers, &item.SspMediaCustomers)
		item.ParamsJson = paramsJson.String
		item.MaxAppVersion = maxAppVersion.String
		unmarshalInt64Slice(regionProvinceIds, &item.RegionProvinceIds)
		unmarshalInt64Slice(regionCityIds, &item.RegionCityIds)
		data = append(data, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("adx ctr adjust rule rows error: %w", err)
	}
	return data, nil
}

func unmarshalInt64Slice(s sql.NullString, dst *[]int64) {
	if !s.Valid || s.String == "" {
		return
	}
	_ = json.Unmarshal([]byte(s.String), dst)
}

func unmarshalStringSlice(s sql.NullString, dst *[]string) {
	if !s.Valid || s.String == "" {
		return
	}
	_ = json.Unmarshal([]byte(s.String), dst)
}

func unmarshalJSON(s sql.NullString, dst any) {
	if !s.Valid || s.String == "" {
		return
	}
	_ = json.Unmarshal([]byte(s.String), dst)
}
