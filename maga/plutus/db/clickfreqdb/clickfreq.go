package clickfreqdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/spf13/cast"
)

type ClickFreqDB struct {
	DB *sql.DB `inject:"db"`

	adv  map[int64]int64
	uuid map[int64]int64
}

func (cf *ClickFreqDB) InitKV(config map[string]string) (any, error) {
	var err error
	cf.adv, cf.uuid, err = cf.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new zone templatechecker DB error: %w", err)
	}
	go cf.asyncLoad()
	return cf, nil
}

func (cf *ClickFreqDB) Get() (map[int64]int64, map[int64]int64) {
	return cf.adv, cf.uuid
}

func (cf *ClickFreqDB) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		advs, uuids, err := cf.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load zone templatechecker error: %v", err)
			continue
		}
		cf.adv = advs
		cf.uuid = uuids
	}
}

func (cf *ClickFreqDB) load(ctx context.Context) (map[int64]int64, map[int64]int64, error) {
	rows, err := cf.DB.QueryContext(ctx, `SELECT  product_uuid, advertiser_id , click_limit FROM uv_click_frequency_control_config WHERE stat = 1`)
	if err != nil {
		return nil, nil, fmt.Errorf("execute click freq sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, nil, fmt.Errorf("query click freq error: %w", err)
	}

	advLimit := make(map[int64]int64, len(cf.adv)+1)
	uuidLimit := make(map[int64]int64, len(cf.uuid)+1)
	for rows.Next() {
		var advs, uuids sql.NullString
		var clickLimit sql.NullInt64
		if err := rows.Scan(&uuids, &advs, &clickLimit); err != nil {
			return nil, nil, fmt.Errorf("scan click freq error: %w", err)
		}
		cf.parseData(ctx, advs, clickLimit, advLimit)
		cf.parseData(ctx, uuids, clickLimit, uuidLimit)
	}
	return advLimit, uuidLimit, nil
}

func (cf *ClickFreqDB) parseData(ctx context.Context, ids sql.NullString, limit sql.NullInt64, data map[int64]int64) {
	if !ids.Valid {
		return
	}
	if ids.String == "" {
		return
	}
	if !limit.Valid {
		return
	}
	limitValue := limit.Int64
	var idsValue []string

	if e := json.Unmarshal([]byte(ids.String), &idsValue); e != nil {
		log.Errorf(ctx, "parse click freq error: %s", e.Error())
		return
	}
	for _, id := range idsValue {
		data[cast.ToInt64(id)] = limitValue
	}
}
