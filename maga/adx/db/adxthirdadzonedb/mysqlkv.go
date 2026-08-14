package adxthirdadzonedb

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB           *sql.DB `inject:"db"`
	data         map[Key]*adxthirdadzone.AdxThirdAdZone
	thirdZIDData map[Key]*adxthirdadzone.AdxThirdAdZone
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, thirdZIDData, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx third DB error: %w", err)
	}
	m.data = data
	m.thirdZIDData = thirdZIDData
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key Key) (*adxthirdadzone.AdxThirdAdZone, error) {
	switch key.Type {
	case 0:
		return m.data[key], nil
	default:
		return m.thirdZIDData[key], nil
	}
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ *adxthirdadzone.AdxThirdAdZone) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, thirdZIDData, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx order error: %s", err)
			continue
		}
		m.data = result
		m.thirdZIDData = thirdZIDData
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[Key]*adxthirdadzone.AdxThirdAdZone, map[Key]*adxthirdadzone.AdxThirdAdZone, error) {
	rows, err := m.DB.QueryContext(ctx, "SELECT third_zid, zone_id, zone_ids, dsp_id,platform_id, status, info, extension from adx_third_adzone")
	if err != nil {
		return nil, nil, fmt.Errorf("execute adx third_adzone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, nil, fmt.Errorf("query adx third_adzone  error: %w", rows.Err())
	}
	data := make(map[Key]*adxthirdadzone.AdxThirdAdZone)
	thirdZIDData := make(map[Key]*adxthirdadzone.AdxThirdAdZone)
	for rows.Next() {
		var tmpInfo sql.NullString
		var tmpExtension sql.NullString

		item := &adxthirdadzone.AdxThirdAdZone{
			Info:      &adxthirdadzone.Info{},
			Extension: &adxthirdadzone.Extension{},
		}
		err = rows.Scan(&item.ThZoneID, &item.ZoneID, &item.ZoneIDs, &item.DSPID,
			&item.PlatformID, &item.Status, &tmpInfo, &tmpExtension)
		if err != nil {
			return nil, nil, err
		}
		if tmpInfo.Valid && tmpInfo.String != "" {
			if err := json.Unmarshal(byteconv.StringToBytes(tmpInfo.String), item.Info); err != nil {
				log.Errorf(ctx, "third_ad_zone parse info error: %s", err)
			}
		}
		if tmpExtension.Valid && tmpExtension.String != "" {
			if err := json.Unmarshal(byteconv.StringToBytes(tmpExtension.String), item.Extension); err != nil {
				log.Errorf(ctx, "third_ad_zone parse extension error: %s", err)
			}
		}
		zoneIDs := strings.Split(item.ZoneIDs, ",")
		if len(zoneIDs) == 0 {
			zoneIDs = []string{strconv.FormatInt(item.ZoneID, 10)}
		}
		for _, zoneID := range zoneIDs {
			zone, err := strconv.ParseInt(zoneID, 10, 64)
			if err != nil {
				log.Errorf(ctx, "third_ad_zone parse zone_id error: %s", err)
			}
			if item.PlatformID == 0 {
				item.PlatformID = 1
				temp := new(adxthirdadzone.AdxThirdAdZone)
				temp = item
				data[Key{DspID: temp.DSPID, ZoneID: zone, Platform: temp.PlatformID, Type: 0}] = temp
				item.PlatformID = 2
				if temp.ThZoneID != "" {
					thirdZIDData[Key{ZoneID: zone, ThZoneID: temp.ThZoneID, Type: 1}] = temp
				}
			}
			data[Key{DspID: item.DSPID, ZoneID: zone, Platform: item.PlatformID, Type: 0}] = item
			if item.ThZoneID != "" {
				thirdZIDData[Key{ZoneID: zone, ThZoneID: item.ThZoneID, Type: 1}] = item
			}
		}
	}
	return data, thirdZIDData, nil
}
