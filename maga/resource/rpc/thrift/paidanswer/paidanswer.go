package paidanswer

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	"git.in.zhihu.com/thrift-go/qa_go_thrift/paid_answer"
)

type PaidAnswer struct {
}

func (p *PaidAnswer) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return paid_answer.NewPaidAnswerServiceClient(thriftClient), nil
}
