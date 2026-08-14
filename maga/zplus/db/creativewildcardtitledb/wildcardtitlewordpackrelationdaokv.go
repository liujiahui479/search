package creativewildcardtitledb

import (
	"context"
	"fmt"
	"git.in.zhihu.com/go/borm"
)

type WildcardTitleWordPackRelationDaoKey struct {
	titleIDs []int64
}

type WildcardTitleWordPackRelationDaoKV struct {
	DBName       string    `inject:"dbName"`
	DatabaseBorm *borm.ORM `resource:"databaseBorm"`
}

func (kv *WildcardTitleWordPackRelationDaoKV) InitKV(config map[string]string) (any, error) {
	fmt.Println("dbName:", kv.DBName)
	return kv, nil
}

func NewWildcardTitleWordPackRelationDaoKV(dbName string) *WildcardTitleWordPackRelationDaoKV {
	return &WildcardTitleWordPackRelationDaoKV{DBName: dbName}
}

func (kv *WildcardTitleWordPackRelationDaoKV) Get(ctx context.Context, key *WildcardTitleWordPackRelationDaoKey) ([]*WildcardTitleWordPackRelationModel, error) {
	items := make([]*WildcardTitleWordPackRelationModel, 0, len(key.titleIDs))
	err := getResourceOrm(kv.DBName).Where(borm.Eq{"wildcard_title_id": key.titleIDs}).All(ctx, &items)
	return items, err
}

func (kv *WildcardTitleWordPackRelationDaoKV) Set(ctx context.Context, key *WildcardTitleWordPackRelationDaoKey, v []*WildcardTitleWordPackRelationModel) error {
	panic("implement me")
}

func (kv *WildcardTitleWordPackRelationDaoKV) Del(ctx context.Context, key *WildcardTitleWordPackRelationDaoKey) error {
	panic("implement me")
}

func getResourceOrm(dbName string) *borm.ORM {
	if dbName != "" {
		return borm.New().UseStore(dbName)
	}

	return borm.New()
}
