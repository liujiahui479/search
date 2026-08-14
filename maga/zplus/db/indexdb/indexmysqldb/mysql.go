package indexmysqldb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	pageSize       int = 2000
	initContentCnt int = 50000
)

const (
	LoadTiming = "maga.zhiplus.index.load.db.timing"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`
}

func NewMysqlKV(db *sql.DB) *MysqlKV {
	cfKV := &MysqlKV{DB: db}

	return cfKV
}

func (m *MysqlKV) Load(ctx context.Context) (map[int64]string, error) {
	now := time.Now()
	defer func() {
		statsd.Timing(LoadTiming, time.Since(now))
	}()

	var lastID int64 = 0

	result := make(map[int64]string, initContentCnt)
	for {
		rows, err := m.DB.QueryContext(ctx, `SELECT id,creative_id, message 
			FROM zplus_index 
			WHERE state = 1 and id > ? 
			ORDER BY id 
			LIMIT ?`, lastID, pageSize)
		if err != nil {
			return nil, fmt.Errorf("execute load  sql error: %w", err)
		}

		if rows.Err() != nil {
			return nil, fmt.Errorf("load row error: %w", err)
		}

		hasRows := false
		for rows.Next() {
			var ID int64
			var creativeID int64
			var msg string
			if err = rows.Scan(&ID, &creativeID, &msg); err != nil {
				return nil, fmt.Errorf("load scan error: %w", err)
			}
			result[creativeID] = msg
			lastID = ID
			hasRows = true
		}

		rows.Close()

		if !hasRows {
			break
		}
	}
	log.Infof(ctx, "mysql len result is %v \n", len(result))

	hostname, _ := os.Hostname()
	statsd.Gauge(fmt.Sprintf("zplus.index.mysql.%v.load", hostname), float64(len(result)))

	return result, nil
}
