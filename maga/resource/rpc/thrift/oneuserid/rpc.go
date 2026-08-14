package oneuserid

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-user_prod/user_prod_thrift/one_user_id"
)

type OneUserID struct {
}

func (*OneUserID) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return one_user_id.NewOneUserIDServiceClient(thriftClient), nil
}
