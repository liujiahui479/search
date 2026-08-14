package iosappdb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	dmp_app "git.in.zhihu.com/one-rpc-go/thrift-dmp_app_thrift/dmp_app_thrift"
)

type RPCKV struct {
	Cache      cache.Cache        `inject:"cache"`
	AppService dmp_app.AppService `inject:"app"`
}

func NewRPCKV(appService dmp_app.AppService) (*RPCKV, error) {
	store := &RPCKV{
		AppService: appService,
	}

	return store, nil
}

func (s *RPCKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache[string, *IOSAppInfo](s.Cache, s)
	}
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, bundle string) (*IOSAppInfo, error) {

	param := s.constructParam(bundle)

	res, err := s.AppService.GetIosApp(ctx, param)
	if err != nil {
		return nil, err
	}

	if res != nil {
		return &IOSAppInfo{
			Score:   res.Score,
			Comment: res.ReviewCount,
		}, nil
	}
	return &IOSAppInfo{}, nil
}

func (s *RPCKV) Set(ctx context.Context, bundle string, appInfo *IOSAppInfo) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, bundle string) error {
	panic("not implemented")
}

func (s *RPCKV) constructParam(bundle string) *dmp_app.GetIosAppParam {
	req := dmp_app.NewGetIosAppParam()
	req.Bundle = &bundle
	return req
}
