package hasread

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-moneta-plus/moneta_plus_thrift"
)

type HasRead struct{}

func (h *HasRead) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return moneta_plus_thrift.NewHasReadServiceClient(thriftClient), nil
}
