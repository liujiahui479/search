package deviceprice

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/tagconv"

	"git.in.zhihu.com/one-rpc-go/thrift-deviced/device_thrift"
)

type RPCClient struct {
	client *device_thrift.DeviceServiceClient
}

func NewRPCClient(client *device_thrift.DeviceServiceClient) *RPCClient {
	return &RPCClient{client: client}
}

func (c *RPCClient) GetDevicePrice(ctx context.Context, brand, model string) (int64, error) {

	price, err := c.client.GetDevicePrice(ctx, brand, model)
	if err != nil {
		return tagconv.DevicePriceInValid, err
	}

	return tagconv.DevicePrice(price), nil
}
