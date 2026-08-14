package blackdb

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	blackUserIDs   []int64
	blackMemberIDs map[int64]struct{}
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.blackUserIDs, m.blackMemberIDs, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new black DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key int64) (Val, error) {
	result := Val{IsExist: false}
	if _, ok := m.blackMemberIDs[key]; ok {
		result.UserIDs = m.blackUserIDs
		result.IsExist = ok
		return result, nil
	}
	return result, nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ Val) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		blu, blm, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async black error: %v", err)
			continue
		}
		m.blackUserIDs = blu
		m.blackMemberIDs = blm
	}
}

func (m *MysqlKV) load(ctx context.Context) ([]int64, map[int64]struct{}, error) {
	rows, err := m.DB.QueryContext(ctx, `select item_id,type from black where status=0`)
	if err != nil {
		return nil, nil, fmt.Errorf("execute black sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, nil, fmt.Errorf("query black error: %w", err)
	}

	blackUserIDs := make([]int64, 0)
	blackMemberIDs := make(map[int64]struct{})
	for rows.Next() {
		fe := &dbBlack{}
		if err = rows.Scan(&fe.ItemID, &fe.Type); err != nil {
			return nil, nil, fmt.Errorf("scan black error: %w", err)
		}
		itemID, e := strconv.ParseInt(fe.ItemID, 10, 64)
		if e != nil {
			log.Errorf(ctx, "darwin black parse int error: %v %s", e, fe.ItemID)
			continue
		}
		switch fe.Type {
		case blackTypeMember:
			blackMemberIDs[itemID] = struct{}{}
		case blackTypeUser:
			blackUserIDs = append(blackUserIDs, itemID)
		}
	}
	return blackUserIDs, blackMemberIDs, nil
}
