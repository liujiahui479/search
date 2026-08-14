package martaudit

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/thrift-go/ad_smartaudit_thrift"
)

type ISmartAudit struct {
}

func (m *ISmartAudit) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return ad_smartaudit_thrift.NewISmartAuditServiceClient(thriftClient), nil
}
