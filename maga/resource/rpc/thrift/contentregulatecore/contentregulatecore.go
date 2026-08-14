package contentregulatecore

import (
	"git.in.zhihu.com/one-rpc-go/thrift-content-regulate-core/content_regulate_core_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type ContentRegulateCore struct {
}

func (u *ContentRegulateCore) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return content_regulate_core_thrift.NewContentRegulateCoreServiceClient(thriftClient), nil
}
