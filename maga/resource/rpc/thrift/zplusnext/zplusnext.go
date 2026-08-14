package zplusnext

import (
	"git.in.zhihu.com/one-rpc-go/thrift-promotion-deliver-thrift/promotion_deliver_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type ZplusNext struct{}

func (a *ZplusNext) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return promotion_deliver_thrift.NewPromotionDeliverServiceClient(thriftClient), nil
}
