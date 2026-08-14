package adxorderdb

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const statusDataValid = 1

type MysqlKV struct {
	DB   *sql.DB `inject:"db"`
	data map[int64][]*adxorder.AdxOrder
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx order DB error: %w", err)
	}
	m.data = data
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(ctx context.Context, key Key) ([]*adxorder.AdxOrder, error) {
	if key.DspID >= 0 && key.DealID > 0 {
		return m.getPreviewOrder(ctx, key.ZoneID, key.DspID, key.DealID)
	}
	zoneData := m.data[key.ZoneID]
	if len(zoneData) == 0 {
		return nil, nil
	}
	return m.getOrders(m.data[key.ZoneID])
}

func (m *MysqlKV) getOrders(orders []*adxorder.AdxOrder) ([]*adxorder.AdxOrder, error) {
	results := make([]*adxorder.AdxOrder, 0, len(orders))
	for _, item := range orders {
		if item.Status != statusDataValid {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

func (m *MysqlKV) getPreviewOrder(ctx context.Context, zoneID, dspID, dealID int64) ([]*adxorder.AdxOrder, error) {
	for _, item := range m.data {
		for _, order := range item {
			if order.DspID == dspID && order.DealID == dealID {
				return []*adxorder.AdxOrder{order}, nil
			}
		}
	}
	query := fmt.Sprintf(`select id, deal_id, dsp_id, cpm_limit, request_limit, price, priority, type, zone_ids,
		freq_interval, date_begin, date_end, status, test_users, targeting, traffic_ctrl, info, budget, extension,third_zid,cost_type,ai_audit from adx_order where  dsp_id=%d and deal_id=%d`, dspID, dealID)
	data, err := m.loadDB(ctx, query)
	if err != nil {
		log.Errorf(ctx, "load adx order error: %s", err)
		return nil, nil
	}
	if len(data) == 0 {
		return nil, nil
	}
	return data[zoneID], nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ []*adxorder.AdxOrder) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx order error: %s", err)
			continue
		}
		m.data = result
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64][]*adxorder.AdxOrder, error) {
	query := fmt.Sprintf(`select id, deal_id, dsp_id, cpm_limit, request_limit, price, priority, type, zone_ids,
		freq_interval, date_begin, date_end, status, test_users, targeting, traffic_ctrl, info, budget, extension,
		third_zid,cost_type,ai_audit from adx_order where status not in (0,9) and (date_begin <= '%s' OR date_begin IS NULL) AND (date_end >= '%s' OR date_end IS NULL)`, time.Now().Add(time.Hour).Format("2006-01-02"), time.Now().Format("2006-01-02"))
	return m.loadDB(ctx, query)
}

func (m *MysqlKV) loadDB(ctx context.Context, query string) (map[int64][]*adxorder.AdxOrder, error) {
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("execute adx order sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx order  error: %w", rows.Err())
	}
	data := make(map[int64][]*adxorder.AdxOrder)
	for rows.Next() {
		item := &adxorder.AdxOrder{
			Targeting: &adxorder.Targeting{},
			Info:      &adxorder.Info{},
		}
		var zoneIDs sql.NullString
		var tmpTestUsers sql.NullString
		var tmpTargeting sql.NullString
		var tmpTrafficCtrl sql.NullString
		var tmpInfo sql.NullString
		var tmpBudget sql.NullString
		var tmpExtension sql.NullString
		var tmpDateBegin sql.NullTime
		var tmpDateEnd sql.NullTime

		err = rows.Scan(&item.ID, &item.DealID, &item.DspID, &item.CPMLimit, &item.RequestDailyLimit, &item.Price, &item.Priority, &item.Type, &zoneIDs,
			&item.FreqInterval, &tmpDateBegin, &tmpDateEnd, &item.Status, &tmpTestUsers, &tmpTargeting,
			&tmpTrafficCtrl, &tmpInfo, &tmpBudget, &tmpExtension, &item.ThirdZid, &item.CostType, &item.AIAudit)
		if err != nil {
			return nil, fmt.Errorf("scan adx order  error: %w", err)
		}

		if tmpInfo.Valid && tmpInfo.String != "" {
			if err = json.Unmarshal(byteconv.StringToBytes(tmpInfo.String), item.Info); err != nil {
				log.Errorf(ctx, "rtb order parse info error: %s", err)
			}
		}

		if zoneIDs.Valid {
			for _, val := range strings.Split(zoneIDs.String, ",") {
				adZoneID, err := strconv.ParseInt(strings.Trim(val, " "), 10, 64)
				if err != nil {
					return nil, fmt.Errorf("rtb order parse zondIDs error: %w", err)
				}
				item.ZoneIDs = append(item.ZoneIDs, adZoneID)
			}
		}

		if tmpTestUsers.Valid && tmpTestUsers.String != "" {
			for _, val := range strings.Split(tmpTestUsers.String, ",") {
				tmpUser, err := strconv.ParseInt(strings.Trim(val, " "), 10, 64)
				if err != nil {
					log.Errorf(ctx, "rtb order parse test_users error: %s", err)
					continue
				}
				item.TestUsers = append(item.TestUsers, tmpUser)
			}
		}

		if tmpTargeting.Valid && tmpTargeting.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(tmpTargeting.String), &item.Targeting)
			if err != nil {
				log.Errorf(ctx, "rtb order parse targeting error: %v", err)
			}
		}

		if tmpTrafficCtrl.Valid && tmpTrafficCtrl.String != "" {
			item.TrafficCtrl = item.TrafficCtrl.ParseString(ctx, tmpTrafficCtrl.String)
		}

		if tmpBudget.Valid && tmpBudget.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(tmpBudget.String), &item.Budget)
			if err != nil {
				log.Errorf(ctx, "rtb order parse budget error: %v", err)
			}
		}

		if tmpExtension.Valid && tmpExtension.String != "" {
			item.Extension = &adxorder.Extension{}
			err = json.Unmarshal(byteconv.StringToBytes(tmpExtension.String), &item.Extension)
			if err != nil {
				log.Errorf(ctx, "rtb order parse extension error: %v", err)
			}
		}
		if tmpDateBegin.Valid {
			item.DateBegin = &tmpDateBegin.Time
		}
		if tmpDateEnd.Valid {
			item.DateEnd = &tmpDateEnd.Time
		}

		for _, zoneID := range item.ZoneIDs {
			if _, ok := data[zoneID]; !ok {
				data[zoneID] = []*adxorder.AdxOrder{item}
			} else {
				data[zoneID] = append(data[zoneID], item)
			}
		}
	}
	return data, nil
}
