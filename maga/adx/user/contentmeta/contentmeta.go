package contentmeta

import (
	"context"
	"strconv"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/answerdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/questiondb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

const adInterval = 9

// @TYPE: user
type Content struct {
	*user.Logger

	AnswerKV   db.KV[answerdb.Key, *answerdb.AnswerMeta]       `inject:"answer_kv"`
	QuestionKV db.KV[questiondb.Key, *questiondb.QuestionMeta] `inject:"question_kv"`
}

func (c *Content) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = user.NewLogger(name, config)
	c.LogFunc = c.Content
	return c, nil
}

func (c *Content) Content(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	modelCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if !adxModel.IsQAZone(modelCtx.ZoneID) {
		return nil
	}
	if modelCtx.ContentMeta.AnswerToken > 0 {
		c.setAnswerInfo(ctx, modelCtx)
	} else if modelCtx.ContentMeta.QuestionToken > 0 {
		c.setQuestionInfo(ctx, modelCtx)
	}
	if modelCtx.ZoneID != int64(adzone.AdZoneID_ADZONE_WEB_OA_FEED) || modelCtx.ContentMeta.QuestionID == 0 {
		return nil
	}
	if modelCtx.ContentMeta.AnswerCount == 0 {
		c.setQuestionInfo(ctx, modelCtx)
	}
	adPosition := c.getWebAnswerListAdPosition(adxCtx, modelCtx.ContentMeta.AnswerCount)
	requestCtx.GetBizContext().Headers["ad_position"] = strconv.FormatInt(adPosition, 10)
	return nil
}

func (c *Content) setAnswerInfo(ctx context.Context, modelCtx *modelContext.Context) {
	answerInfo, _ := c.AnswerKV.Get(ctx, answerdb.Key{AnswerToken: modelCtx.ContentMeta.AnswerToken})
	if answerInfo.GetAnswerID() > 0 {
		modelCtx.ContentMeta.AnswerID = answerInfo.GetAnswerID()
		modelCtx.ContentMeta.AnswerMemberID = answerInfo.GetAnswerMemberID()
	}
	if answerInfo.GetQuestionID() > 0 {
		modelCtx.ContentMeta.QuestionID = answerInfo.GetQuestionID()
	}
}

func (c *Content) setQuestionInfo(ctx context.Context, modelCtx *modelContext.Context) {
	questionInfo, _ := c.QuestionKV.Get(ctx, questiondb.Key{QuestionToken: modelCtx.ContentMeta.QuestionToken})
	if questionInfo.GetQuestionID() == 0 {
		return
	}
	modelCtx.ContentMeta.QuestionID = questionInfo.GetQuestionID()
	modelCtx.ContentMeta.QuestionMemberID = questionInfo.GetMemberID()
	modelCtx.ContentMeta.QuestionTopics = questionInfo.GetTopics()
	modelCtx.ContentMeta.AnswerCount = questionInfo.GetAnswerCount()
}

func (c *Content) getWebAnswerListAdPosition(modelCtx *adxContext.Context, answerCount int64) int64 {
	adPositions := int64(-1)
	startIndex := modelCtx.PageOffset * modelCtx.PageLimit
	for i := int64(3); i <= startIndex+modelCtx.PageLimit; i += adInterval {
		if i > startIndex {
			adPositions = i
			break
		}
	}
	if adPositions > answerCount {
		return -1
	}
	return adPositions
}
