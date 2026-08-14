package zonedb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type AsyncKV struct {
	DB *sql.DB `inject:"db"`

	zones map[int64]*Zone
}

func NewAsyncKV(db *sql.DB) (*AsyncKV, error) {
	store := &AsyncKV{DB: db}

	zones, err := store.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("load zones: %w", err)
	}

	store.zones = zones

	go store.asyncLoad()

	return store, nil
}

func (s *AsyncKV) InitKV(config map[string]string) (any, error) {
	zones, err := s.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("load zones: %w", err)
	}

	s.zones = zones

	go s.asyncLoad()

	return s, nil
}

func (s *AsyncKV) Get(ctx context.Context, id int64) (*Zone, error) {
	zone, ok := s.zones[id]
	if !ok {
		return nil, db.ErrNotFound
	}
	return zone, nil
}

func (s *AsyncKV) Set(ctx context.Context, id int64, zone *Zone) error {
	panic("not implemented")
}

func (s *AsyncKV) Del(ctx context.Context, id int64) error {
	panic("not implemented")
}

func (s *AsyncKV) asyncLoad() {
	const intervalSeconds = 60

	for {

		time.Sleep(time.Duration(rand.Intn(intervalSeconds)+intervalSeconds) * time.Second)

		ctx := context.Background()
		zones, err := s.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load zones: %v", err)
			continue
		}

		if len(zones) == 0 {
			continue
		}

		s.zones = zones
	}
}

func (s *AsyncKV) load(ctx context.Context) (map[int64]*Zone, error) {
	rows, err := s.DB.QueryContext(ctx, `select id, status, content_bid_floor, follow_bid_floor, voteup_bid_floor, comment_bid_floor from zone`)
	if err != nil {
		return nil, fmt.Errorf("execute sql: %w", err)
	}
	defer rows.Close()

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("query zones: %w", err)
	}

	//nolint:mnd // 当前有 27 个广告位，预分配 32 个空间
	zones := make(map[int64]*Zone, 32)

	for rows.Next() {
		zone := &Zone{}
		if err = rows.Scan(&zone.ID, &zone.Status, &zone.CPCBidFloor, &zone.FollowBidFloor, &zone.VoteUpBidFloor, &zone.CommentBidFloor); err != nil {
			return nil, fmt.Errorf("scan zone: %w", err)
		}
		zones[zone.ID] = zone
	}

	return zones, nil
}
