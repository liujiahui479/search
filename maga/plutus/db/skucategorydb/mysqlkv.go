package skucategorydb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	skuCategory map[int64][]int64
}

func NewMysqlKV(db *sql.DB) (*MysqlKV, error) {
	scKV := &MysqlKV{DB: db}
	var err error
	if scKV.skuCategory, err = scKV.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new sku category DB error : %w", err)
	}
	go scKV.asyncLoad()
	return scKV, err
}

func (m *MysqlKV) InitKV(config map[string]string) (any, error) {
	var err error
	if m.skuCategory, err = m.load(context.Background()); err != nil {
		return nil, fmt.Errorf("new sku category DB error : %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, categoryID int64) ([]int64, error) {

	if categoryID == 0 {
		for _, subCategorys := range m.skuCategory {
			if len(subCategorys) > 0 {
				categoryID = subCategorys[rand.Intn(len(subCategorys))]
				break
			}
		}
	}

	tpl, ok := m.skuCategory[categoryID]
	if !ok {
		return nil, fmt.Errorf("sku category not found: %v", categoryID)
	}
	return tpl, nil
}

func (m *MysqlKV) Set(_ context.Context, _ int64, _ []int64) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		skuCategory, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load sku category error: %v", err)
			continue
		}
		m.skuCategory = skuCategory
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[int64][]int64, error) {
	rows, err := m.DB.QueryContext(ctx, `select id,parent_id from sku_category where id>0 and parent_id >0`)
	if err != nil {
		return nil, fmt.Errorf("execute sku category sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query sku category error: %w", err)
	}

	scs := make(map[int64][]int64)
	for rows.Next() {
		sc := &dbSkuCategory{}
		if err = rows.Scan(&sc.ID, &sc.ParentID); err != nil {
			return nil, fmt.Errorf("scan sku category error: %w", err)
		}
		scs[sc.ParentID] = append(scs[sc.ParentID], sc.ID)
	}
	return scs, nil
}
