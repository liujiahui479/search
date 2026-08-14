package zonedb

import (
	"context"

	"github.com/chenyanchen/db"
)

type mockKV struct {
	zones map[int64]*Zone
}

func NewMockKV(zones map[int64]*Zone) *mockKV {
	return &mockKV{zones: zones}
}

func (s *mockKV) Get(ctx context.Context, id int64) (*Zone, error) {
	zone, ok := s.zones[id]
	if !ok {
		return nil, db.ErrNotFound
	}
	return zone, nil
}

func (s *mockKV) Set(ctx context.Context, k int64, v *Zone) error { return nil }
func (s *mockKV) Del(ctx context.Context, k int64) error          { return nil }
