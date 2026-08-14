package relationscorecacheonly

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/relationscoredb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RelationScoreCacheOnly struct {
	*mapping.Paginator

	RelationScoreKV db.BatchKV[relationscoredb.Key, *zplusItem.Relation] `inject:"relationScoreKV"`
}

func New(name string, config map[string]string, kv db.BatchKV[relationscoredb.Key, *zplusItem.Relation]) *RelationScoreCacheOnly {
	res := &RelationScoreCacheOnly{
		Paginator:       mapping.NewPaginator(name, config),
		RelationScoreKV: kv,
	}
	res.Func = res.bizMapping
	return res
}

func (r *RelationScoreCacheOnly) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.bizMapping
	return r, nil
}

func (r *RelationScoreCacheOnly) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	originalTitles := make([]*zplusItem.Title, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		originalTitles = append(originalTitles, bizItem.OriginalTitle)
	}

	query := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query
	keys := generateKeys(originalTitles, query)
	resp, err := r.RelationScoreKV.Get(ctx, keys)
	if err != nil {
		return items, err
	}

	for _, title := range originalTitles {
		relation, ok := resp[relationscoredb.Key{Query: query, TitleID: title.ID, CacheID: title.CacheID}]
		if !ok {
			continue
		}
		title.Relation = relation
	}

	return items, nil
}

func generateKeys(titles []*zplusItem.Title, query string) []relationscoredb.Key {
	keys := make([]relationscoredb.Key, 0, len(titles))

	for _, title := range titles {
		key := relationscoredb.Key{
			Query:   query,
			TitleID: title.ID,
			CacheID: title.CacheID,
			Title:   title.Title,
		}
		keys = append(keys, key)
	}
	return keys
}
