package zonedb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	zones map[int64]*Zone
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	store := &MysqlKV{DB: db}

	zones, err := store.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new  zones DB: %w", err)
	}

	store.zones = zones

	go store.asyncLoad()

	return store, nil
}

func (s *MysqlKV) InitKV(config map[string]string) (any, error) {
	zones, err := s.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new  zones DB: %w", err)
	}
	s.zones = zones
	go s.asyncLoad()
	return s, nil
}

func (s *MysqlKV) Get(_ context.Context, zoneID int64) (*Zone, error) {
	zone, ok := s.zones[zoneID]
	if !ok {
		return nil, fmt.Errorf("zone not found: %v", zoneID)
	}
	return zone, nil
}

func (s *MysqlKV) Set(_ context.Context, _ int64, _ *Zone) error {
	panic("not implemented")
}

func (s *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (s *MysqlKV) asyncLoad() {
	const intervalSeconds = 60

	for {

		time.Sleep(time.Duration(rand.Intn(intervalSeconds)+intervalSeconds) * time.Second)

		ctx := context.Background()
		zones, err := s.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load zones error: %v", err)
			continue
		}

		if len(zones) == 0 {
			continue
		}

		s.zones = zones
	}
}

func (s *MysqlKV) load(ctx context.Context) (map[int64]*Zone, error) {
	rows, err := s.DB.QueryContext(ctx, `select zone_id, bid_floor, cpm_bid_floor, ocpc_second_bid_floor, ocpm_second_bid_floor,status,zone_name from zone`)
	if err != nil {
		return nil, fmt.Errorf("execute zone sql error: %w", err)
	}
	defer rows.Close()

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("query zones error: %w", err)
	}

	zones := make(map[int64]*Zone)
	for rows.Next() {
		zone := &Zone{}
		if err = rows.Scan(&zone.ID, &zone.CpcBidFloor, &zone.CpmBidFloor, &zone.OCPCSecondBidFloor, &zone.OCPMSecondBidFloor, &zone.Status, &zone.ZoneName); err != nil {
			return nil, fmt.Errorf("scan zone error: %w", err)
		}
		zones[zone.ID] = zone
	}
	return zones, nil
}
