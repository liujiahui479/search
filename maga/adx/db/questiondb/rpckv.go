package questiondb

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-qa_go/qa_go_thrift/question"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RPCKV struct {
	Cache cache.Cache              `inject:"cache"`
	RPC   question.QuestionService `inject:"rpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *QuestionMeta](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, key Key) (*QuestionMeta, error) {
	questionInfo, err := r.getQuestionMeta(ctx, key)
	if err != nil || questionInfo == nil {
		return nil, err
	}
	meta := &QuestionMeta{}
	if questionInfo.GetMeta() != nil {
		meta.QuestionID = questionInfo.GetMeta().GetID()
		meta.MemberID = questionInfo.GetMeta().GetMemberID()
		meta.QuestionToken = questionInfo.GetMeta().GetURLToken()
	}
	if questionInfo.GetRelated() != nil {
		meta.AnswerCount = questionInfo.GetRelated().GetAnswerCount()
		meta.Topics = questionInfo.GetRelated().GetTopics()
	}
	return meta, err
}

func (r *RPCKV) Set(_ context.Context, _ Key, _ *QuestionMeta) error {
	return nil
}

func (r *RPCKV) Del(_ context.Context, _ Key) error {
	return nil
}

func (r *RPCKV) getQuestionMeta(ctx context.Context, questionMeta Key) (*question.QuestionStruct, error) {
	param := &question.BatchGetQuestionParam{
		WithFields: &[]string{question.QuestionMetaField, question.QuestionRelatedField},
	}
	if questionMeta.QuestionToken > 0 {
		param.URLTokens = []int64{questionMeta.QuestionToken}
	}
	if questionMeta.QuestionID > 0 {
		param.Ids = []int64{questionMeta.QuestionID}
	}
	result, err := r.RPC.BatchGetQuestion(ctx, param)
	for _, val := range result {
		return val, nil
	}
	return nil, err
}
