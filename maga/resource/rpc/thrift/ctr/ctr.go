package ctr

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/ad_ctr_thrift"
)

type Ctr struct{}

func (c *Ctr) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return ad_ctr_thrift.NewAdCtrServiceClient(thriftClient), nil
}
