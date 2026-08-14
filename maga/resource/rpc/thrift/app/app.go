package app

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_app_thrift/dmp_app_thrift"
)

type App struct{}

func (a *App) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return dmp_app_thrift.NewAppServiceClient(thriftClient), nil
}
