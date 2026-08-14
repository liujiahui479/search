package zticket

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/thrift-go/zticket_thrift/warehouse"
)

type Zticket struct {
}

func (z *Zticket) GenerateResource(name string, config map[string]string) (any, error) {
	client, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := warehouse.NewWarehouseServiceClient(client)
	return serviceClient, nil
}
