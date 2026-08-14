package flowexcludedb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	flowExclude map[int64]*model.FlowExclude
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	feKV := &MysqlKV{DB: db}
	var err error
	if feKV.flowExclude, err = feKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new flow exclude DB error : %w", err)
	}
	go feKV.asyncLoad()
	return feKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.flowExclude, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new flow exclude DB error : %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, advertiserID int64) (*model.FlowExclude, error) {
	zone, ok := m.flowExclude[advertiserID]
	if !ok {
		return nil, nil //nolint:nilnil
	}
	return zone, nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ *model.FlowExclude) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		flowExclude, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load flow exclude error: %v", err)
			continue
		}
		m.flowExclude = flowExclude
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64]*model.FlowExclude, error) {
	rows, err := m.DB.QueryContext(ctx, `select user_id,flow_type,user_type,refresh_type from flow_exclude where status=0`)
	if err != nil {
		return nil, fmt.Errorf("execute flow exclude sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query flow exclude error: %w", err)
	}

	fes := make(map[int64]*model.FlowExclude)
	for rows.Next() {
		fe := &model.FlowExclude{}
		if err = rows.Scan(&fe.AdvertiserID, &fe.FlowType, &fe.UserType, &fe.RefreshType); err != nil {
			return nil, fmt.Errorf("scan flow exclude error: %w", err)
		}
		fes[fe.AdvertiserID] = fe
	}
	return fes, nil
}
