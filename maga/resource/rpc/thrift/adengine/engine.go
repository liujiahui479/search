package adengine

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
)

type AdEngine struct {
}

func (a *AdEngine) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return assigner_engine_thrift.NewAssignerAdengineServiceClient(thriftClient), nil
}
