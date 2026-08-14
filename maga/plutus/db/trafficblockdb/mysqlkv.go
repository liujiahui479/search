package trafficblockdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	trafficBlock map[int64]*TrafficBlock
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	tbKV := &MysqlKV{DB: db}
	var err error
	if tbKV.trafficBlock, err = tbKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new traffic block DB error: %w", err)
	}
	go tbKV.asyncLoad()
	return tbKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	m.trafficBlock, err = m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new traffic block DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, advertiserID int64) (*TrafficBlock, error) {
	tb, ok := m.trafficBlock[advertiserID]
	if !ok {
		return nil, fmt.Errorf("traffic block not found: %v", advertiserID)
	}
	return tb, nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *TrafficBlock) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		trafficBlock, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load traffic block error: %v", err)
			continue
		}
		m.trafficBlock = trafficBlock
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*TrafficBlock, error) {
	rows, err := m.DB.QueryContext(ctx, `select advertiser_id,ad_zone_ids,template_name from traffic_blocking  where status=1`)
	if err != nil {
		return nil, fmt.Errorf("execute traffic block sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query traffic block limit error: %w", err)
	}
	tls := make(map[int64]*TrafficBlock)
	for rows.Next() {
		tl := &TrafficBlock{}
		if err = rows.Scan(&tl.AdvertiserID, &tl.Zone, &tl.TemplateName); err != nil {
			return nil, fmt.Errorf("scan traffic block limit error: %w", err)
		}
		if tl.Templates, err = m.parseTemplate(tl.TemplateName); err != nil {
			log.Errorf(ctx, "traffic block parse templatechecker error: %v templates :%s", err, tl.TemplateName)
			continue
		}
		if tl.AdZoneIDs, err = m.parseAdZoneIDs(tl.Zone); err != nil {
			log.Errorf(ctx, "traffic block parse zone error: %v zone :%s", err, tl.Zone)
			continue
		}
		tls[tl.AdvertiserID] = tl
	}
	return tls, nil
}

func (m *MysqlKV) parseTemplate(tpl string) ([]string, error) {
	var template []string
	if tpl == "" {
		return template, nil
	}
	if e := json.Unmarshal(byteconv.StringToBytes(tpl), &template); e != nil {
		return nil, fmt.Errorf("parse templatechecker error: %w templatechecker: %v", e, tpl)
	}
	return template, nil
}

func (m *MysqlKV) parseAdZoneIDs(azi string) ([]int64, error) {
	var adZoneIDs []int64
	if azi == "" {
		return adZoneIDs, nil
	}
	if e := json.Unmarshal(byteconv.StringToBytes(azi), &adZoneIDs); e != nil {
		return nil, fmt.Errorf("parse templatechecker error: %w ad zone ids : %v", e, azi)
	}
	return adZoneIDs, nil
}
