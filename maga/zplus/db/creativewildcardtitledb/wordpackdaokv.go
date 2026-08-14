package creativewildcardtitledb

import (
	"context"

	"git.in.zhihu.com/go/borm"
)

type WordPackDaoKey struct {
	ids []int64
}

type WordPackDaoKV struct {
	DBName       string    `inject:"DBName"`
	DatabaseBorm *borm.ORM `resource:"databaseBorm"`
}

func (kv *WordPackDaoKV) InitKV(config map[string]string) (any, error) {
	return kv, nil
}

func NewWordPackDaoKV(dbName string) *WordPackDaoKV {
	return &WordPackDaoKV{DBName: dbName}
}

func (kv *WordPackDaoKV) Get(ctx context.Context, key *WordPackDaoKey) ([]*WordPackModel, error) {
	items := make([]*WordPackModel, 0, len(key.ids))
	err := getResourceOrm(kv.DBName).Where(borm.Eq{"word_pack_id": key.ids}).All(ctx, &items)
	return items, err
}

func (kv *WordPackDaoKV) Set(ctx context.Context, key *WordPackDaoKey, v []*WordPackModel) error {
	panic("implement me")
}

func (kv *WordPackDaoKV) Del(ctx context.Context, key *WordPackDaoKey) error {
	panic("implement me")
}
