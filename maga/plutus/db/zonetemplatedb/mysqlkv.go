package zonetemplatedb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MySQLKV struct {
	DB *sql.DB `inject:"db"`

	zoneTemplate map[int64][]int64
}

func NewMysqlKV(db *sql.DB) (*MySQLKV, error) {
	ztKV := &MySQLKV{DB: db}
	var err error
	if ztKV.zoneTemplate, err = ztKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new zone templatechecker DB error: %w", err)
	}
	go ztKV.asyncLoad()
	return ztKV, err
}

func (m *MySQLKV) InitKV(config map[string]string) (any, error) {
	var err error
	m.zoneTemplate, err = m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new zone templatechecker DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MySQLKV) Get(_ context.Context, zoneID int64) ([]int64, error) {
	tpl, ok := m.zoneTemplate[zoneID]
	if !ok {
		return nil, fmt.Errorf("zone templatechecker not found: %v", zoneID)
	}
	return tpl, nil
}

func (m *MySQLKV) Set(_ context.Context, _ int64, _ []int64) error {
	panic("not implemented")
}

func (m *MySQLKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MySQLKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		zoneTemplate, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load zone templatechecker error: %v", err)
			continue
		}
		m.zoneTemplate = zoneTemplate
	}
}

func (m *MySQLKV) load(ctx context.Context) (map[int64][]int64, error) {
	rows, err := m.DB.QueryContext(ctx, `select zone_id,template_id from zone_template`)
	if err != nil {
		return nil, fmt.Errorf("execute zone templatechecker sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query zone templatechecker error: %w", err)
	}

	ztpls := make(map[int64][]int64)
	for rows.Next() {
		ztpl := &zoneTemplate{}
		if err = rows.Scan(&ztpl.ZoneID, &ztpl.TemplateID); err != nil {
			return nil, fmt.Errorf("scan zone templatechecker error: %w", err)
		}
		ztpls[ztpl.ZoneID] = append(ztpls[ztpl.ZoneID], ztpl.TemplateID)
	}
	return ztpls, nil
}
