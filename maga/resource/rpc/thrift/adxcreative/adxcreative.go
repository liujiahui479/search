package adxcreative

import (
	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type AdxCreative struct {
}

func (a *AdxCreative) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return adx_dsp_thrift.NewAdxDspServiceClient(thriftClient), nil
}
