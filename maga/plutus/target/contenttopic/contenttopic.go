package contenttopic

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-qa_go/qa_go_thrift/question"
	"git.in.zhihu.com/one-rpc-go/thrift-zhuanlan/zhuanlan_thrift/article"
)

type TopicLogic struct {
	*target.Logger

	QuestionClient question.QuestionService `inject:"question"`
	ArticleClient  article.ArticleService   `inject:"article"`
}

func NewTopicLogic(name string, config map[string]string,
	questionClient question.QuestionService, articleClient article.ArticleService,
) *TopicLogic {
	res := &TopicLogic{
		Logger:         target.NewLogger(name, config),
		QuestionClient: questionClient,
		ArticleClient:  articleClient,
	}
	res.LogFunc = res.topic
	return res
}

func (t *TopicLogic) InitLogic(name string, config map[string]string) (any, error) {
	t.Logger = target.NewLogger(name, config)
	t.LogFunc = t.topic
	return t, nil
}

func (t *TopicLogic) topic(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	if !zone.IsTopicZone(requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	questionID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextQuestionID
	if questionID > 0 {
		return t.questionTopic(ctx, requestCtx, questionID)
	}
	articleID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID
	if articleID > 0 {
		return t.articleTopic(ctx, requestCtx, articleID)
	}
	return nil
}

func (t *TopicLogic) questionTopic(ctx context.Context, requestCtx *model.FrameRequestContext, questionID int64) error {
	param := t.buildQuestionParam(questionID)
	res, err := t.QuestionClient.BatchGetQuestion(ctx, param)
	if err != nil {
		log.Errorf(ctx, "target: topic batch get question error[%s]", err.Error())
	}
	if len(res) == 0 {
		return nil
	}
	topic := t.parseQuestionTopic(res)
	if len(topic) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextTopic = typeconv.ToPointer(topic)
	}
	return nil
}

func (t *TopicLogic) buildQuestionParam(questionID int64) *question.BatchGetQuestionParam {
	param := question.NewBatchGetQuestionParam()
	param.Ids = []int64{questionID}
	fields := []string{question.QuestionRelatedField}
	param.WithFields = &fields
	return param
}

func (t *TopicLogic) parseQuestionTopic(qss map[int64]*question.QuestionStruct) []int64 {
	for _, qs := range qss {
		if qs == nil || !qs.IsSetRelated() {
			continue
		}
		return qs.Related.Topics
	}
	return nil
}

func (t *TopicLogic) articleTopic(ctx context.Context, requestCtx *model.FrameRequestContext, articleID int64) error {
	param := t.buildArticleParam(articleID)
	res, err := t.ArticleClient.GetArticle(ctx, param)
	if err != nil {
		log.Errorf(ctx, "target: topic get article error[%s]", err.Error())
	}
	if res == nil {
		return nil
	}
	topic := t.parseArticleTopic(res)
	if len(topic) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextTopic = typeconv.ToPointer(topic)
	}
	return nil
}

func (t *TopicLogic) buildArticleParam(articleID int64) *article.GetArticleParam {
	param := article.NewGetArticleParam()
	param.ID = &articleID
	fields := []string{article.ArticleMetaField}
	param.WithFields = &fields
	return param
}

func (t *TopicLogic) parseArticleTopic(res *article.Article) []int64 {
	if res == nil || !res.IsSetMeta() {
		return nil
	}
	return res.Meta.Topics
}
