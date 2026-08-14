package clickfrequncydb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	clickFrequency map[int64]*ClickFrequency
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	cfKV := &MysqlKV{DB: db}
	var err error
	if cfKV.clickFrequency, err = cfKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new click frequency DB error: %w", err)
	}
	go cfKV.asyncLoad()
	return cfKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.clickFrequency, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new click frequency DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key Key) (*Val, error) {
	switch key.DataType {
	case ClickFrequencyDataTypeLen:
		return &Val{Lens: len(m.clickFrequency)}, nil
	case ClickFrequencyDataType:
		cf, ok := m.clickFrequency[key.CreativeID]
		if !ok {
			return nil, fmt.Errorf("click frequency not found: %v", key.CreativeID)
		}
		return &Val{ClickFrequency: cf}, nil
	}
	return nil, fmt.Errorf("click frequency not found: %v", key.CreativeID)
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ *Val) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		clickFrequency, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load click frequency error: %v", err)
			continue
		}
		m.clickFrequency = clickFrequency
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*ClickFrequency, error) {
	rows, err := m.DB.QueryContext(ctx, `select creative_id,interval_second from click_frequency where status = 1`)
	if err != nil {
		return nil, fmt.Errorf("execute click frequency sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query click frequency error: %w", err)
	}

	cfs := make(map[int64]*ClickFrequency)
	for rows.Next() {
		cf := &ClickFrequency{}
		if err = rows.Scan(&cf.CreativeID, &cf.Interval); err != nil {
			return nil, fmt.Errorf("scan click frequency error: %w", err)
		}
		cfs[cf.CreativeID] = cf
	}
	return cfs, nil
}
