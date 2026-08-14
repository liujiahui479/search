package rtadb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type RtaKV struct {
	DB *sql.DB `inject:"db"`

	protocolMap *map[string]ProtocolTyp
	rta         map[int64]*RTAInfo
}

func (m *RtaKV) InitKV(config map[string]string) (any, error) {
	if err := apollo.Monitoring("application", "rta_protocol_setting", apollo.ParseAsJSON[map[string]ProtocolTyp], &m.protocolMap); err != nil {
		log.Errorf(context.Background(), "monitoring sdk_launch_config: %s", err)
	}
	var err error
	if m.rta, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new rta DB error: %w", err)
	}
	log.Warnf(context.Background(), "init rta DB success, %d rta info loaded", len(m.rta))
	go m.asyncLoad()
	return m, nil
}

func (m *RtaKV) Get(_ context.Context, advertiserID int64) (*RTAInfo, error) {
	rta, ok := m.rta[advertiserID]
	if !ok {
		return nil, fmt.Errorf("rta not found: %d", advertiserID)
	}
	return rta, nil
}

func (m *RtaKV) Set(_ context.Context, _ int64, _ *RTAInfo) error {
	panic("not implemented")
}

func (m *RtaKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *RtaKV) asyncLoad() {
	for {
		time.Sleep(time.Minute * 10)
		ctx := context.Background()
		rta, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load rta error: %v", err)
			continue
		}
		m.rta = rta
	}
}

func (m *RtaKV) load(ctx context.Context) (map[int64]*RTAInfo, error) {
	if m.protocolMap == nil {
		return nil, fmt.Errorf("protocol map is nil")
	}
	if len(*m.protocolMap) == 0 {
		return nil, fmt.Errorf("protocol map is empty")
	}

	rows, err := m.DB.QueryContext(ctx,
		`select token,qps_rate,bid_url,advertiser_ids,blockrule,request_fields,state from rta_info where state=1`)
	if err != nil {
		return nil, fmt.Errorf("execute rta sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query rta error: %w", rows.Err())
	}

	out := make(map[int64]*RTAInfo)
	for rows.Next() {
		r := &row{}
		if err = rows.Scan(&r.Token, &r.QpsRate, &r.BidURL, &r.AdvertiserIDs, &r.BlockRule, &r.RequestFields, &r.State); err != nil {
			return nil, fmt.Errorf("scan rta error: %w", err)
		}
		if r.AdvertiserIDs == "" {
			log.Errorf(ctx, "advertiser_ids is empty: %+v", r)
			continue
		}
		info := r.toRtaInfo(*m.protocolMap)
		if info.RTAProtocol == 0 {
			continue
		}
		for _, id := range r.parseAdvertiserIDs(r.AdvertiserIDs) {
			out[id] = info
		}
	}

	return out, nil
}
