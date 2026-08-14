package adxblackuserdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	data map[int64]bool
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

func (m *MysqlKV) Get(_ context.Context, key int64) (bool, error) {
	return m.data[key], nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ bool) error {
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

func (m *MysqlKV) load(ctx context.Context) (map[int64]bool, error) {
	rows, err := m.DB.QueryContext(ctx, `select member_id from adx_black_user where status=1`)
	if err != nil {
		return nil, fmt.Errorf("execute adx zone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx zone error: %w", rows.Err())
	}
	data := make(map[int64]bool)
	for rows.Next() {
		var memberID sql.NullInt64

		err = rows.Scan(&memberID)
		if err != nil {
			return nil, err
		}
		if memberID.Valid {
			data[memberID.Int64] = true
		}
	}
	return data, nil
}
