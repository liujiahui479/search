package adxcreativedb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RPCKV struct {
	Cache  cache.Cache                  `inject:"cache"`
	Client adx_dsp_thrift.AdxDspService `inject:"rpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *adx_dsp_thrift.AdxCreative](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, key Key) (*adx_dsp_thrift.AdxCreative, error) {
	param := &adx_dsp_thrift.GetAdxCreativeParam{
		DspID: key.DspID,
		Cids:  []string{key.CreativeID},
	}
	res, err := r.Client.GetAdxCreative(ctx, param)
	if err != nil {
		return nil, fmt.Errorf("GetCreativeSafe param:%d|%s error: %w", key.DspID, key.CreativeID, err)
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("GetCreativeSafe param:%d|%s error: %s", key.DspID, key.CreativeID, "no data")
	}
	return res[0], nil
}

func (r *RPCKV) Set(context.Context, Key, *adx_dsp_thrift.AdxCreative) error {
	return nil
}

func (r *RPCKV) Del(context.Context, Key) error {
	return nil
}
