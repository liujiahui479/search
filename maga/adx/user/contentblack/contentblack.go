package contentblack

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/articledb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/sensitivecontentdb"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-zhuanlan/zhuanlan_thrift/article"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/answerdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/blackcontentdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/questiondb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: user
type BlackUpdate struct {
	*user.Logger

	AnswerKV           db.KV[answerdb.Key, *answerdb.AnswerMeta]       `inject:"answer_kv"`
	QuestionKV         db.KV[questiondb.Key, *questiondb.QuestionMeta] `inject:"question_kv"`
	ArticleKV          db.KV[articledb.Key, *article.Article]          `inject:"article_kv"`
	BlackContentKV     db.KV[blackcontentdb.Key, bool]                 `inject:"black_content_kv"`
	SensitiveContentKV db.KV[sensitivecontentdb.Key, bool]             `inject:"sensitive_kv"`
}

func (b *BlackUpdate) InitLogic(name string, config map[string]string) (any, error) {
	b.Logger = user.NewLogger(name, config)
	b.LogFunc = b.Update
	return b, nil
}

func (b *BlackUpdate) Update(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().ContentMeta.QuestionID > 0 {
		go b.updateQuestion(context.Background(), requestCtx, user)
	}

	if requestCtx.GetBizContext().ContentMeta.AnswerID > 0 {
		go b.updateAnswer(context.Background(), requestCtx, user)
	}

	if requestCtx.GetBizContext().ContentMeta.ArticleID > 0 {
		go b.updateArticle(context.Background(), requestCtx, user)
	}
	return nil
}

func (b *BlackUpdate) updateQuestion(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) {

	topicIDs := requestCtx.GetBizContext().ContentMeta.QuestionTopics
	questionID := requestCtx.GetBizContext().ContentMeta.QuestionID
	questionMemberID := requestCtx.GetBizContext().ContentMeta.QuestionMemberID

	if len(topicIDs) == 0 || questionMemberID == 0 {
		question, _ := b.QuestionKV.Get(ctx, questiondb.Key{QuestionID: questionID})
		topicIDs = question.GetTopics()
		questionMemberID = question.GetMemberID()
		requestCtx.GetBizContext().ContentMeta.QuestionTopics = topicIDs
		requestCtx.GetBizContext().ContentMeta.QuestionMemberID = question.GetMemberID()
	}

	sensitiveQuestionKey := sensitivecontentdb.Key{
		questionID,
		sensitivecontentdb.ContentTypeQuestion,
	}

	for _, topicID := range topicIDs {
		if ibt, _ := b.BlackContentKV.Get(ctx, blackcontentdb.Key{TopicID: topicID}); ibt {
			b.SensitiveContentKV.Set(ctx, sensitiveQuestionKey, true)
			break
		}
		if ibt, _ := b.BlackContentKV.Get(ctx, blackcontentdb.Key{ZTicketTopicID: topicID}); ibt {
			b.SensitiveContentKV.Set(ctx, sensitiveQuestionKey, true)
			break
		}
	}

	if questionMemberID == 0 {
		return
	}
	if ibm, _ := b.BlackContentKV.Get(ctx, blackcontentdb.Key{ContentMemberID: questionMemberID}); ibm {
		b.SensitiveContentKV.Set(ctx, sensitiveQuestionKey, true)
	}
}

func (b *BlackUpdate) updateAnswer(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) {
	answerID := requestCtx.GetBizContext().ContentMeta.AnswerID
	answerMemberID := requestCtx.GetBizContext().ContentMeta.AnswerMemberID
	if answerMemberID == 0 {
		answerInfo, _ := b.AnswerKV.Get(ctx, answerdb.Key{AnswerID: answerID})
		answerMemberID = answerInfo.GetAnswerMemberID()
		requestCtx.GetBizContext().ContentMeta.AnswerMemberID = answerInfo.GetAnswerMemberID()
	}
	if answerMemberID == 0 {
		return
	}
	if ibm, _ := b.BlackContentKV.Get(ctx, blackcontentdb.Key{ContentMemberID: answerMemberID}); ibm {
		b.SensitiveContentKV.Set(ctx, sensitivecontentdb.Key{ContentType: sensitivecontentdb.ContentTypeAnswer, ContentID: answerID}, true)
	}
}

func (b *BlackUpdate) updateArticle(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) {
	articleID := requestCtx.GetBizContext().ContentMeta.ArticleID
	articleMeta, err := b.ArticleKV.Get(ctx, articledb.Key{ID: articleID})
	if err != nil {
		log.Errorf(ctx, "[BlackUpdate] get article meta err: %v", err)
		return
	}

	for _, topicID := range articleMeta.Meta.Topics {
		if ibm, _ := b.BlackContentKV.Get(ctx, blackcontentdb.Key{ZTicketTopicID: topicID}); ibm {
			b.SensitiveContentKV.Set(ctx, sensitivecontentdb.Key{ContentType: sensitivecontentdb.ContentTypeArticle, ContentID: articleID}, true)
			break
		}
	}
}
