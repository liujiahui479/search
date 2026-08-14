package adxspecialdaysecuritydb

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
)

type MysqlDB struct {
	DB         *sql.DB `inject:"db"`
	creativeID map[string]struct{}
	dspID      []int64
}

func (m *MysqlDB) InitKV(_ map[string]string) (any, error) {
	m.creativeID = m.load()
	m.dspID = m.loadDspData()
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlDB) Get(dspID int64, creativeID string) bool {
	if len(m.dspID) == 0 {
		return false
	}

	if !slices.Contains(m.dspID, dspID) {
		return false
	}
	_, ok := m.creativeID[creativeID]
	if ok {
		return false
	}
	return true
}

func (m *MysqlDB) asyncLoad() {
	for {
		time.Sleep(time.Hour)
		result := m.load()
		if len(result) > 0 {
			m.creativeID = result
		}
	}
}

func (m *MysqlDB) loadDspData() []int64 {
	dspIDStr := config.GetString("SPECIAL_DAY_SECURITY_CONFIG", "[]")
	var dspIDs []int64
	if err := json.Unmarshal([]byte(dspIDStr), &dspIDs); err != nil {
		log.Errorf(context.Background(), "json unmarshal dsp id failure: %v", err)
	}
	return dspIDs
}

func (m *MysqlDB) load() map[string]struct{} {
	rows, _ := m.DB.Query("SELECT creative_id from adx_human_creative")
	defer rows.Close()
	creativeIDs := make(map[string]struct{}, 10000)
	for rows.Next() {
		var creativeID string
		err := rows.Scan(&creativeID)
		if err != nil {
			log.Errorf(context.Background(), "load creative_id error %v", err)
		}
		creativeIDs[creativeID] = struct{}{}
	}
	return creativeIDs
}
