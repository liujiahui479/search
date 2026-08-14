package creativewildcardtitledb

import (
	"context"

	"git.in.zhihu.com/go/borm"
)

type CreativeWildcardTitleDaoKey struct {
	creativeIDs []int64
}

type CreativeWildcardTitleDaoKV struct {
	DBName       string    `inject:"DBName"`
	DatabaseBorm *borm.ORM `resource:"databaseBorm"`
}

func (r *CreativeWildcardTitleDaoKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func NewCreativeWildcardTitleDaoKV(dbName string) *CreativeWildcardTitleDaoKV {
	return &CreativeWildcardTitleDaoKV{DBName: dbName}
}

func (r *CreativeWildcardTitleDaoKV) Get(ctx context.Context, key *CreativeWildcardTitleDaoKey) ([]*WildcardCreativeRelationModel, error) {
	items := make([]*WildcardCreativeRelationModel, 0, len(key.creativeIDs))
	err := getResourceOrm(r.DBName).Where(borm.Eq{"creative_id": key.creativeIDs}).All(ctx, &items)
	return items, err
}

func (r *CreativeWildcardTitleDaoKV) Set(ctx context.Context, key *CreativeWildcardTitleDaoKey, v []*WildcardCreativeRelationModel) error {
	panic("implement me")
}

func (r *CreativeWildcardTitleDaoKV) Del(ctx context.Context, key *CreativeWildcardTitleDaoKey) error {
	panic("implement me")
}
