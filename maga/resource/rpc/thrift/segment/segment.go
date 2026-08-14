package segment

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/zai_pb_thrift"
)

type Segment struct{}

func (r *Segment) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}

	return zai_pb_thrift.NewSegmentServiceClient(thriftClient), nil

}
