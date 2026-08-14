package rtadb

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

	rta map[int64]*RTAInfo
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	rtaKV := &MysqlKV{DB: db}
	var err error
	if rtaKV.rta, err = rtaKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new rta DB error: %w", err)
	}
	go rtaKV.asyncLoad()
	return rtaKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.rta, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new rta DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, advertiserID int64) (*RTAInfo, error) {
	rta, ok := m.rta[advertiserID]
	if !ok {
		return nil, fmt.Errorf("rta not found: %v", advertiserID)
	}
	return rta, nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *RTAInfo) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		rta, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load rta error: %v", err)
			continue
		}
		m.rta = rta
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*RTAInfo, error) {
	rows, err := m.DB.QueryContext(ctx, `select token,qps_rate,bid_url,advertiser_ids,blockrule,request_fields from rta_info where status=1`)
	if err != nil {
		return nil, fmt.Errorf("execute rta sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query rta error: %w", err)
	}

	fes := make(map[int64]*RTAInfo)
	for rows.Next() {
		r := &RTAInfo{}
		if err = rows.Scan(&r.Token, &r.QPSRate, &r.BidURL, &r.AdvertiserIDs, &r.BlockRule, &r.RequestFields); err != nil {
			return nil, fmt.Errorf("scan rta error: %w", err)
		}

		if r.AdvertiserIDs == "" {
			log.Errorf(ctx, "advertiser_ids is empty: %v", r)
			continue
		}
		aids, err := m.parseAdvertiserIDs(r.AdvertiserIDs)
		if err != nil {
			log.Errorf(ctx, "parse advertiser id error: %v %s", err, r.AdvertiserIDs)
			continue
		}

		block, err := m.parseBlock(r.BlockRule)
		if err != nil {
			log.Errorf(ctx, "parse block rule error: %v %s", err, r.BlockRule)
			continue
		}

		if block != nil {
			r.Frequency = block.Frequency
			r.InvalidRequestAvailable = block.InvalidRequestAvailable

			r.BlockZone = make(map[int64]struct{}, len(block.ZoneID))
			for _, zone := range block.ZoneID {
				r.BlockZone[zone] = struct{}{}
			}

			r.BlockTime = make(map[int64]struct{}, len(block.Time))
			for _, h := range block.Time {
				r.BlockTime[h] = struct{}{}
			}
		}
		r.Fields, err = m.parseRequestFields(r.RequestFields)
		if err != nil {
			log.Errorf(ctx, "parse request fields error: %v %s", err, r.RequestFields)
			continue
		}

		for _, id := range aids {
			fes[id] = r
		}
	}
	return fes, nil
}

func (m *MysqlKV) parseBlock(blockRule string) (*blockConfig, error) {
	if blockRule == "" {
		return nil, fmt.Errorf("blockRule is empty")
	}
	var block *blockConfig
	if err := json.Unmarshal(byteconv.StringToBytes(blockRule), &block); err != nil {
		return nil, err
	}
	return block, nil
}

func (m *MysqlKV) parseRequestFields(requestField string) ([]string, error) {
	var requestFields []string
	if err := json.Unmarshal(byteconv.StringToBytes(requestField), &requestFields); err != nil {
		return nil, err
	}
	return requestFields, nil
}

func (m *MysqlKV) parseAdvertiserIDs(advertiserID string) ([]int64, error) {
	var advertiserIDs []int64
	if err := json.Unmarshal(byteconv.StringToBytes(advertiserID), &advertiserIDs); err != nil {
		return nil, err
	}
	return advertiserIDs, nil
}
