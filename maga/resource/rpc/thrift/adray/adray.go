package adray

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/thrift-go/ad_ray_thrift"
)

type AdRay struct {
}

func (a *AdRay) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return ad_ray_thrift.NewAdRayServiceClient(thriftClient), nil
}
