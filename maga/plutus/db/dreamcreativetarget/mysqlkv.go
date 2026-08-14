package dreamcreativetarget

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	zmCreativeConfig map[int64]map[string][]string
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	var err error
	if m.zmCreativeConfig, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new dreamcreativetarget DB error : %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, k Key) (bool, error) {

	if len(m.zmCreativeConfig) == 0 || len(m.zmCreativeConfig[k.CreativeID]) == 0 {
		return true, nil
	}
	data, ok := m.zmCreativeConfig[k.CreativeID][k.ChannelID]

	if !ok {
		return false, nil
	}

	if len(data) == 0 {
		return true, nil
	}
	return slices.Contains(data, k.PosID), nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ bool) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		data, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load flow exclude error: %v", err)
			continue
		}
		m.zmCreativeConfig = data
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]map[string][]string, error) {
	rows, err := m.DB.QueryContext(ctx, `SELECT creative_id,channel_pos from zm_creative_config where business_type=2 and channel_pos !=''`)
	if err != nil {
		return nil, fmt.Errorf("execute zm_creative_config  sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query zm_creative_config  error: %w", err)
	}
	fes := make(map[int64]map[string][]string)
	for rows.Next() {
		var creativeID int64
		var channelPos sql.NullString
		if err = rows.Scan(&creativeID, &channelPos); err != nil {
			return nil, fmt.Errorf("scan zm_creative_config  error: %w", err)
		}
		if creativeID == 0 {
			log.Error(ctx, "creative_id is 0")
			continue
		}
		if !channelPos.Valid {
			log.Error(ctx, "channel_pos is empty")
			continue
		}
		var channelPosIDs map[string][]string
		err = json.Unmarshal([]byte(channelPos.String), &channelPosIDs)
		if err != nil {
			log.Error(ctx, "unmarshal channel_pos error: %w", err)
			continue
		}
		fes[creativeID] = channelPosIDs
	}
	return fes, nil
}
