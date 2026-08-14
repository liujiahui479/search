package relation

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-member_thrift/member_thrift/relation"
)

type Relation struct{}

func (r *Relation) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return relation.NewRelationServiceClient(thriftClient), nil
}
