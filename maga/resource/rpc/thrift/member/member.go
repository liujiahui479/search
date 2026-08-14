package member

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-member_thrift/member_thrift/member"
)

type Member struct{}

func (r *Member) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return member.NewMemberServiceClient(thriftClient), nil
}
