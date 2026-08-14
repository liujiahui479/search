package adxadzonedb

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	data map[int64]*adxadzone.AdxAdZone
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx zone DB error: %w", err)
	}
	m.data = data
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key int64) (*adxadzone.AdxAdZone, error) {
	return m.data[key], nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *adxadzone.AdxAdZone) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx zone error: %s", err)
			continue
		}
		m.data = result
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*adxadzone.AdxAdZone, error) {
	rows, err := m.DB.QueryContext(ctx, `select id, ad_zone_id, price, android_price, freq_interval, dsp_freq_interval,tpl, black_cates, status, info from adx_ad_zone where status != 0`)
	if err != nil {
		return nil, fmt.Errorf("execute adx zone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx zone error: %w", rows.Err())
	}
	data := make(map[int64]*adxadzone.AdxAdZone)
	for rows.Next() {
		var tplStr, blackCateStr, infoStr sql.NullString
		item := &adxadzone.AdxAdZone{
			Info: &adxadzone.Info{},
		}
		err = rows.Scan(&item.ID, &item.ZoneID, &item.Price, &item.AndroidPrice, &item.FreqInterval, &item.DspFreqInterval, &tplStr, &blackCateStr, &item.Status, &infoStr)
		if err != nil {
			return nil, err
		}
		if tplStr.Valid {

			for _, val := range strings.Split(tplStr.String, ",") {
				if intTp, err := strconv.ParseInt(strings.Trim(val, " "), 10, 64); err == nil {
					item.Templates = append(item.Templates, intTp)
				}
			}
		}
		if blackCateStr.Valid {

			for _, val := range strings.Split(blackCateStr.String, ",") {
				item.BlackCates = append(item.BlackCates, strings.Trim(val, " "))
			}
		}

		if infoStr.Valid && infoStr.String != "" {
			err = json.Unmarshal([]byte(infoStr.String), item.Info)
			if err != nil {
				return nil, err
			}
		}
		data[item.ZoneID] = item
	}
	return data, nil
}
