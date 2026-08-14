package relationscoredb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	query_profile "git.in.zhihu.com/pb-go/search-proto/query-profile"
)

type contextKey struct{}

type Context struct {
	ZaRequestID  string
	Query        string
	QueryProfile *query_profile.QueryProfile
	MemberID     int64
	Platform     promotion_deliver.Platform
	Titles       map[string]*item.Title
}

func NewContext(ctx context.Context, c *Context) context.Context {
	return context.WithValue(ctx, contextKey{}, c)
}

func FromContext(ctx context.Context) (*Context, bool) {
	c, ok := ctx.Value(contextKey{}).(*Context)
	return c, ok
}
