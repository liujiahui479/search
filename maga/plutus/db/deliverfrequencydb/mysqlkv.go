package deliverfrequencydb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	deliverFrequency map[Key]*DeliverFrequency
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	dlfKV := &MysqlKV{DB: db}
	var err error
	if dlfKV.deliverFrequency, err = dlfKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new deliver frequency DB error: %w", err)
	}
	go dlfKV.asyncLoad()
	return dlfKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.deliverFrequency, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new deliver frequency DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, k Key) (*DeliverFrequency, error) {
	v, ok := m.deliverFrequency[k]
	if !ok {
		return nil, nil //nolint:nilnil
	}
	return v, nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ *DeliverFrequency) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		deliverFrequency, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load deliver frequency error: %v", err)
			continue
		}
		m.deliverFrequency = deliverFrequency
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[Key]*DeliverFrequency, error) {
	rows, err := m.DB.QueryContext(ctx, `select data_type,uid,interval_asset from plutus_deliver_frequency where state=1`)
	if err != nil {
		return nil, fmt.Errorf("execute deliver frequency sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query deliver frequency error: %w", err)
	}

	dfs := make(map[Key]*DeliverFrequency, 0)
	for rows.Next() {
		dbDf := &dbDeliverFrequency{}
		if err = rows.Scan(&dbDf.DataType, &dbDf.UID, &dbDf.IntervalAsset); err != nil {
			return nil, fmt.Errorf("scan click frequency error: %w", err)
		}
		df := m.parseIntervalAsset(ctx, dbDf.IntervalAsset)
		if df == nil {
			log.Errorf(ctx, "interval asset is empty interval asset: %v", dbDf.IntervalAsset)
			continue
		}
		m.setLine(dbDf, dfs, df)
	}
	return dfs, nil
}

func (m *MysqlKV) setLine(dbDf *dbDeliverFrequency, dfs map[Key]*DeliverFrequency, df *DeliverFrequency) {
	switch dbDf.DataType {
	case DeliverFrequencyTypeCreative:
		if df.Creative == nil {
			return
		}
		df.Creative.Maxtime = maxTimeDefaultValue
		dfs[Key{DeliverFrequencyType: DeliverFrequencyTypeCreative, UID: dbDf.UID}] = df

	case DeliverFrequencyTypeProduct:
		if len(df.Product) == 0 {
			return
		}
		for _, st := range df.Product {
			if st == nil {
				continue
			}
			st.Maxtime = maxTimeDefaultValue
		}
		dfs[Key{DeliverFrequencyType: DeliverFrequencyTypeProduct, UID: dbDf.UID}] = df
	}
}

func (m *MysqlKV) parseIntervalAsset(ctx context.Context, intervalAsset string) *DeliverFrequency {
	var df *DeliverFrequency
	if intervalAsset == "" {
		return nil
	}
	if e := json.Unmarshal(byteconv.StringToBytes(intervalAsset), &df); e != nil {
		log.Errorf(ctx, "parse interval asset error: %v interval asset : %v", e, intervalAsset)
		return nil
	}
	return df
}
