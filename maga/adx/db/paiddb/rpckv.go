package paiddb

import (
	"context"

	"git.in.zhihu.com/thrift-go/qa_go_thrift/paid_answer"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RPCKV struct {
	Cache  cache.Cache                   `inject:"cache"`
	Client paid_answer.PaidAnswerService `inject:"rpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[int64, []int64](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, questionID int64) ([]int64, error) {
	param := paid_answer.NewGetPaidAnswerIdsByQuestionParam()
	param.QuestionID = &questionID
	return r.Client.GetPaidAnswerIdsByQuestion(ctx, param)
}

func (r *RPCKV) Set(_ context.Context, _ int64, _ []int64) error {
	return nil
}

func (r *RPCKV) Del(_ context.Context, _ int64) error {
	return nil
}
