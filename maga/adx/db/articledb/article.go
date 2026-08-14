package articledb

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)
import "git.in.zhihu.com/one-rpc-go/thrift-zhuanlan/zhuanlan_thrift/article"

type ArticleKV struct {
	Cache   cache.Cache            `inject:"cache"`
	Service article.ArticleService `inject:"service"`
}

func (r *ArticleKV) Get(ctx context.Context, k Key) (*article.Article, error) {
	param := &article.GetArticleParam{
		ID:         &k.ID,
		URLToken:   &k.URLToken,
		WithFields: &[]string{article.ArticleMetaField},
	}
	articleMeta, err := r.Service.GetArticle(ctx, param)
	if err != nil {
		return nil, err
	}
	return articleMeta, nil
}

func (r *ArticleKV) Set(ctx context.Context, k Key, v *article.Article) error {
	return nil
}

func (r *ArticleKV) Del(ctx context.Context, k Key) error {
	return nil
}

func (r *ArticleKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *article.Article](r.Cache, r)
	}
	return r, nil
}
