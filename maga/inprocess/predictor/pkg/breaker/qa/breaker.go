package qa

import (
	"context"

	"git.in.zhihu.com/thrift-go/qa_go_thrift"
	"github.com/chenyanchen/breaker"
)

type qaBreaker struct {
	breaker breaker.Breaker
	service qa_go_thrift.QaService
}

func (q qaBreaker) Ping(ctx context.Context) (err error) {
	err = q.breaker.Do(func() (innerErr error) {
		err = q.service.Ping(ctx)
		return err
	})
	return
}

func NewBreaker(service qa_go_thrift.QaService) *qaBreaker {
	return &qaBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}
