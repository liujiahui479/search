package adxdspdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB      *sql.DB `inject:"db"`
	data    map[int64]*adxdsp.AdxDsp
	sdkInfo []*adxdsp.AdxDsp
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, sdkData, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx zone DB error: %w", err)
	}
	m.data = data
	m.sdkInfo = sdkData
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key int64) (*adxdsp.AdxDsp, error) {
	return m.data[key], nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *adxdsp.AdxDsp) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, sdkData, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx zone error: %s", err)
			continue
		}
		m.data = result
		m.sdkInfo = sdkData
	}
}

func (m *MysqlKV) GetSDK() []*adxdsp.AdxDsp {
	return m.sdkInfo
}
func (m *MysqlKV) load(ctx context.Context) (map[int64]*adxdsp.AdxDsp, []*adxdsp.AdxDsp, error) {
	query := `select id, name, transfer_class, system, bid_url,
		api_method, api_header, encrypt_key, encrypt_crc, status, info, extension,
		audit_type, display_name, logo, qps_limit, created, updated from adx_dsp where status != 0`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("execute adx zone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, nil, fmt.Errorf("query adx zone error: %w", rows.Err())
	}
	data := make(map[int64]*adxdsp.AdxDsp)
	sdkData := make([]*adxdsp.AdxDsp, 0)
	for rows.Next() {
		item := &adxdsp.AdxDsp{
			Info:      &adxdsp.Info{},
			Extension: &adxdsp.Extension{},
		}
		var tmpInfo sql.NullString
		var tmpExtension sql.NullString
		var tmpAPIHeader sql.NullString
		err = rows.Scan(&item.ID, &item.Name, &item.TransferClass, &item.System, &item.BidURL,
			&item.APIMethod, &tmpAPIHeader, &item.EncryptKey, &item.EncryptCRC, &item.Status,
			&tmpInfo, &tmpExtension, &item.AuditType, &item.DisplayName, &item.Logo, &item.QPSLimit, &item.Created, &item.Updated)
		if err != nil {
			return nil, nil, err
		}

		if tmpInfo.Valid && tmpInfo.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(tmpInfo.String), item.Info)
			if err != nil {
				return nil, nil, fmt.Errorf("unmarshal %s info failure: %d, %w", tmpInfo.String, item.ID, err)
			}
		}

		if tmpExtension.Valid && tmpExtension.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(tmpExtension.String), item.Extension)
			if err != nil {
				return nil, nil, fmt.Errorf("unmarshal %s info failure: %d, %w", tmpExtension.String, item.ID, err)
			}
		}

		if tmpAPIHeader.Valid && tmpAPIHeader.String != "" {
			item.APIHeaders = map[string]string{}
			err = json.Unmarshal(byteconv.StringToBytes(tmpAPIHeader.String), &item.APIHeaders)
			if err != nil {
				return nil, nil, fmt.Errorf("unmarshal %s APIHeader failure: %d, %w", tmpAPIHeader.String, item.ID, err)
			}
		}
		if item.System == adxdsp.SystemSDK {
			sdkData = append(sdkData, item)
		} else {
			data[item.ID] = item
		}
	}
	return data, sdkData, nil
}
