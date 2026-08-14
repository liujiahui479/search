package dmp

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
)

type Dmp struct{}

func (r *Dmp) GenerateResource(name string, config map[string]string) (any, error) {
	client, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := dmp_user_thrift.NewUserServiceClient(client)
	return serviceClient, nil
}
