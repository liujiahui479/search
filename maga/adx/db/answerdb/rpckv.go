package answerdb

import (
	"context"

	"git.in.zhihu.com/thrift-go/qa_go_thrift/answer"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RPCKV struct {
	Cache cache.Cache          `inject:"cache"`
	PRC   answer.AnswerService `inject:"rpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *AnswerMeta](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, key Key) (*AnswerMeta, error) {
	answerInfo, err := r.getAnswerMeta(ctx, key)
	if err != nil || answerInfo == nil || answerInfo.GetMeta() == nil {
		return nil, err
	}
	return &AnswerMeta{
		AnswerID:       answerInfo.GetMeta().GetID(),
		AnswerToken:    answerInfo.GetMeta().GetURLToken(),
		AnswerMemberID: answerInfo.GetMeta().GetMemberID(),
		QuestionID:     answerInfo.GetMeta().GetQuestionID(),
	}, err
}

func (r *RPCKV) Set(context.Context, Key, *AnswerMeta) error {
	return nil
}

func (r *RPCKV) Del(context.Context, Key) error {
	return nil
}

func (r *RPCKV) getAnswerMeta(ctx context.Context, key Key) (*answer.AnswerStruct, error) {
	param := &answer.BatchGetAnswerParam{
		WithFields: &[]string{answer.AnswerMetaField},
	}
	if key.AnswerToken > 0 {
		param.URLTokens = []int64{key.AnswerToken}
	}
	if key.AnswerID > 0 {
		param.Ids = []int64{key.AnswerID}
	}
	result, err := r.PRC.BatchGetAnswer(ctx, param)
	for _, val := range result {
		return val, nil
	}
	return nil, err
}
