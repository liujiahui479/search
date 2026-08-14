package devicetargetingdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/devicetargeting"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB   *sql.DB `inject:"db"`
	data map[Key]*devicetargeting.DeviceTargeting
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

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load device targeting error: %s", err)
			continue
		}
		m.data = result
	}
}
func (m *MysqlKV) Get(_ context.Context, key Key) (int64, error) {
	val, ok := m.data[key]
	if !ok {
		return 0, nil
	}
	return val.Tag, nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) load(ctx context.Context) (map[Key]*devicetargeting.DeviceTargeting, error) {
	query := `SELECT d_key,d_value,tag from device_targeting`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("execute device targeting sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query device targeting error: %w", rows.Err())
	}
	data := make(map[Key]*devicetargeting.DeviceTargeting)
	for rows.Next() {
		item := &devicetargeting.DeviceTargeting{}
		err = rows.Scan(&item.Key, &item.Value, &item.Tag)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}
