package answer

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/qa_go_thrift/answer"
)

type Answer struct{}

func (r *Answer) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return answer.NewAnswerServiceClient(thriftClient), nil
}
