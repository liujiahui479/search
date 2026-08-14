package shownumdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-zhuanlan/zhuanlan_thrift/article"
	"git.in.zhihu.com/thrift-go/comment_thrift"
	"git.in.zhihu.com/thrift-go/qa_go_thrift/answer"
)

type RPCKV struct {
	Cache          cache.Cache                   `inject:"cache"`
	ArticleService article.ArticleService        `inject:"article"`
	AnswerService  answer.AnswerService          `inject:"answer"`
	CommentService comment_thrift.CommentService `inject:"comment"`
}

func NewRPCKV(
	articleClient article.ArticleService,
	answerClient answer.AnswerService,
	commentClient comment_thrift.CommentService,
) *RPCKV {
	return &RPCKV{
		ArticleService: articleClient,
		AnswerService:  answerClient,
		CommentService: commentClient,
	}
}

func (s *RPCKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache[Key, *ShowNum](s.Cache, s)
	}
	return s, nil
}

func (s *RPCKV) Get(ctx context.Context, content Key) (*ShowNum, error) {
	switch content.ContentType {
	case Answer:
		commentCount := s.getAnswerCommentCount(ctx, content.ContentID)
		voteUpCount := s.getAnswerVoteUpCount(ctx, content.ContentID)
		return &ShowNum{
			CommentNum: commentCount,
			VoteUpNum:  voteUpCount,
		}, nil
	case Article:
		return s.getArticleShowNum(ctx, content.ContentID)
	default:
		return nil, fmt.Errorf("content: %s:%d not implemented ", content.ContentType, content.ContentID)
	}
}

func (s *RPCKV) Set(ctx context.Context, content Key, showNum *ShowNum) error {
	panic("not implemented")
}

func (s *RPCKV) Del(ctx context.Context, content Key) error {
	panic("not implemented")
}

func (s *RPCKV) getAnswerCommentCount(ctx context.Context, contentID int64) (commentCount int64) {

	answerRequest := answer.NewBatchGetAnswerParam()
	answerRequest.Ids = append(answerRequest.Ids, contentID)
	field := []string{answer.AnswerRelatedField}
	answerRequest.WithFields = &field

	res, err := s.CommentService.GetCommentCount(ctx, comment_thrift.CommentType_ANSWER, contentID, 0)
	if err != nil {
		log.Errorf(ctx, "[RPCKV] get answer %d commentCount , err: %+v", contentID, err)
		return 0
	}
	return res
}

func (s *RPCKV) getAnswerVoteUpCount(ctx context.Context, contentID int64) (voteUpCount int64) {

	answerRequest := answer.NewBatchGetAnswerParam()
	answerRequest.Ids = append(answerRequest.Ids, contentID)
	field := []string{answer.AnswerRelatedField}
	answerRequest.WithFields = &field

	res, err := s.AnswerService.BatchGetAnswer(ctx, answerRequest)
	if err != nil {
		log.Errorf(ctx, "[RPCKV] get answer %d commentCount , err: %+v", contentID, err)
		return 0
	}

	for _, answerStruct := range res {
		if answerStruct.IsSetRelated() {
			voteUpCount = answerStruct.GetRelated().GetUpvoteCount()
		}
	}

	return voteUpCount
}

func (s *RPCKV) getArticleShowNum(ctx context.Context, contentID int64) (*ShowNum, error) {

	articleParma := article.NewGetArticleParam()
	articleParma.ID = &contentID
	field := []string{article.ArticleRelatedField}
	articleParma.WithFields = &field

	res, err := s.ArticleService.GetArticle(ctx, articleParma)
	if err != nil {
		log.Errorf(ctx, "[RPCKV] get article %d showNum , err: %+v", contentID, err)
		return nil, err
	}

	if res != nil && res.GetRelated() != nil {
		showNum := &ShowNum{
			CommentNum: res.Related.GetCommentCount(),
			VoteUpNum:  res.Related.GetVoteupCount(),
		}
		return showNum, nil
	}

	return nil, fmt.Errorf("article %d showNum is nil", contentID)
}
