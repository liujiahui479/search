package comment

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/comment_thrift"
)

type Comment struct{}

func (r *Comment) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return comment_thrift.NewCommentServiceClient(thriftClient), nil
}
