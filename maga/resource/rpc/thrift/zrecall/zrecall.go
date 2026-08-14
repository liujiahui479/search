package zrecall

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/zrecall_service_thrift"
)

type Zrecall struct{}

func (r *Zrecall) GenerateResource(name string, config map[string]string) (any, error) {
	client, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := zrecall_service_thrift.NewThriftRecallServiceClient(client)
	return serviceClient, nil
}
