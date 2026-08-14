package contentprod

import (
	"git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type ContentProd struct{}

func (c *ContentProd) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return content.NewContentServiceClient(thriftClient), nil
}
