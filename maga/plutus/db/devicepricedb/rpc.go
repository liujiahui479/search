package devicepricedb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/rpc/deviceprice"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type Key struct {
	Brand string
	Model string
}

type RPCKV struct {
	Cache             cache.Cache            `inject:"cache"`
	DevicePriceClient *deviceprice.RPCClient `inject:"deviceprice"`
}

func (s *RPCKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache[Key, int64](s.Cache, s)
	}
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, k Key) (int64, error) {
	return s.DevicePriceClient.GetDevicePrice(ctx, k.Brand, k.Model)
}

func (s *RPCKV) Set(ctx context.Context, k Key, price int64) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, k Key) error {
	panic("not implemented")
}
