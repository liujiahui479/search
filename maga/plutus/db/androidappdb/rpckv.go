package androidappdb

import (
	"context"
	"strconv"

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

func (s *RPCKV) InitKV(c map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache[string, *AndroidAppInfo](s.Cache, s)
	}
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, pkg string) (*AndroidAppInfo, error) {

	param := s.constructParam(pkg)

	res, err := s.AppService.GetAndroidApp(ctx, param)
	if err != nil {
		return nil, err
	}

	if res != nil && res.DownloadCount != nil {
		downloadNum := strconv.FormatInt(*res.DownloadCount, 10)
		return &AndroidAppInfo{
			DownloadNum:       &downloadNum,
			Score:             res.Score,
			AppPrivacyURL:     res.AppPrivacyURL,
			AppPermissionsURL: res.AppPermissionsURL,
			AppVersion:        res.AppVersion,
			Developer:         res.Developer,
			AppName:           res.Name,
			Description:       res.Info,
		}, nil
	}
	return nil, nil
}

func (s *RPCKV) Set(ctx context.Context, pkg string, appInfo *AndroidAppInfo) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, pkg string) error {
	panic("not implemented")
}

func (s *RPCKV) constructParam(pkg string) *dmp_app.GetAndroidAppParam {
	req := dmp_app.NewGetAndroidAppParam()
	req.Pkg = &pkg
	return req
}
