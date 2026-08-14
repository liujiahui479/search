package adindex

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
)

type AdIndex struct{}

func (a *AdIndex) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return plutus_adindex_thrift.NewAdIndexServiceClient(thriftClient), nil
}
