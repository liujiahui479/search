package deviceprice

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	dprpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/deviceprice"

	"git.in.zhihu.com/one-rpc-go/thrift-deviced/device_thrift"
)

type DevicePrice struct {
}

func (r DevicePrice) GenerateResource(name string, config map[string]string) (any, error) {
	client, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := dprpc.NewRPCClient(device_thrift.NewDeviceServiceClient(client))
	return serviceClient, nil
}
