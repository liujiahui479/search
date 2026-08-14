package zhihuadzone

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	data map[int64]*zhihuadzone.ZhiHuAdZone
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

func (m *MysqlKV) Get(_ context.Context, key int64) (*zhihuadzone.ZhiHuAdZone, error) {
	return m.data[key], nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *zhihuadzone.ZhiHuAdZone) error {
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
			log.Errorf(ctx, "load zhihu zone error: %s", err)
			continue
		}
		m.data = result
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*zhihuadzone.ZhiHuAdZone, error) {
	rows, err := m.DB.QueryContext(ctx, `select id, name, platform, width, height,breq_plutus, strategy, info, status from zh_adzone where status=1 `)
	if err != nil {
		return nil, fmt.Errorf("execute zhihu zone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query zhihu zone error: %w", rows.Err())
	}
	data := make(map[int64]*zhihuadzone.ZhiHuAdZone)
	for rows.Next() {
		var (
			tmpName, tmpInfo   sql.NullString
			tmpWidth, tmpHeiht sql.NullInt64
		)
		item := &zhihuadzone.ZhiHuAdZone{}
		err = rows.Scan(&item.ZoneID, &tmpName, &item.Platform,
			&tmpWidth, &tmpHeiht, &item.BreqPlutus, &item.Strategy, &tmpInfo, &item.Status)
		if err != nil {
			return nil, err
		}
		if tmpName.Valid {
			item.Name = tmpName.String
		}
		if tmpWidth.Valid {
			item.Width = tmpWidth.Int64
		}
		if tmpHeiht.Valid {
			item.Height = tmpHeiht.Int64
		}
		if tmpInfo.Valid && tmpInfo.String != "" {
			item.Info = &zhihuadzone.Info{}
			if err := json.Unmarshal(byteconv.StringToBytes(tmpInfo.String), item.Info); err != nil {
				log.Errorf(ctx, "%d bad info(%s), error(%v)", item.ZoneID, tmpInfo.String, err)
			}

		}
		data[item.ZoneID] = item
	}
	return data, nil
}
