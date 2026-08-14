package adxpackagetargetdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB   *sql.DB `inject:"db"`
	data map[int64][]string
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx app package target DB error: %w", err)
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
			log.Errorf(ctx, "load adx app package target error: %s", err)
			continue
		}
		m.data = result
	}
}

func (m *MysqlKV) Get(_ context.Context, dspID int64) ([]string, error) {
	return m.data[dspID], nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ []string) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) load(ctx context.Context) (map[int64][]string, error) {
	query := `select dsp_id,app_package_name from adx_package_name_target where status=1 and dsp_type=1 `
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query adx app package target error: %w", err)
	}
	defer rows.Close()
	data := make(map[int64][]string)
	for rows.Next() {
		var (
			dspID                int64
			appPackageNameString sql.NullString
		)

		var appPackageName []string
		err = rows.Scan(&dspID, &appPackageNameString)
		if err != nil {
			return nil, fmt.Errorf("scan adx app package target error: %w", err)
		}
		if !appPackageNameString.Valid || appPackageNameString.String == "" {
			continue
		}
		err = json.Unmarshal([]byte(appPackageNameString.String), &appPackageName)
		if err != nil {
			log.Errorf(ctx, " app package target  json.Unmarshal error %s", appPackageNameString.String)
		}
		if len(appPackageName) == 0 {
			continue
		}
		data[dspID] = appPackageName
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("adx app package target rows error: %w", err)
	}
	return data, nil
}
