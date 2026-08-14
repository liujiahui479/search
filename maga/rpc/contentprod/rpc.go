package contentprod

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/apache/thrift/lib/go/thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	content_thrift "git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
)

type RPCClient struct {
	client    *content_thrift.ContentServiceClient
	timeout   time.Duration
	sceneCode string
}

func NewRPCClient(client *content_thrift.ContentServiceClient, timeout time.Duration, sceneCode string) *RPCClient {
	return &RPCClient{
		client:    client,
		timeout:   timeout,
		sceneCode: sceneCode,
	}
}

func (c *RPCClient) BatchGetContentWithField(ctx context.Context, docType model.FrameDocType, contentIDs []int64, memberID int64) (map[int64]*content_thrift.ContentWrapper, error) {
	needWithBody := true
	switch docType {
	case model.FrameDocTypeAnswer:
		return c.batchGetContentProdAnswer(ctx, contentIDs, memberID, needWithBody, false)
	case model.FrameDocTypeQuestion:
		return c.batchGetContentProdQuestion(ctx, contentIDs, memberID, needWithBody, false)
	case model.FrameDocTypeArticle:
		return c.batchGetContentProdArticle(ctx, contentIDs, memberID, needWithBody, false)
	case model.FrameDocTypeZVideo:
		return c.batchGetContentProdVideo(ctx, contentIDs, memberID, needWithBody, false)
	case model.FrameDocTypePin:
		return c.batchGetContentProdPin(ctx, contentIDs, memberID, needWithBody, false)
	default:
		return nil, nil
	}
}

func (c *RPCClient) PaginateGetContentWithField(ctx context.Context, docType model.FrameDocType, contentIDs []int64, memberID int64, pageSize int) map[int64]*content_thrift.ContentWrapper {
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}

	res := make(map[int64]*content_thrift.ContentWrapper, len(contentIDs))
	for _, page := range paginateSlice(contentIDs, pageSize) {
		resp, err := c.BatchGetContentWithField(ctx, docType, page, memberID)
		if err != nil {
			log.Errorf(ctx, "BatchGetContentWithField contentIDs:%v error: %v", page, err)
			continue
		}
		for key, value := range resp {
			res[key] = value
		}
	}
	return res
}

func (c *RPCClient) batchGetContentProd(ctx context.Context, ids []int64, contentCoreType string, memberID int64, withFields *content_thrift.WithFieds) (map[int64]*content_thrift.ContentWrapper, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	param := c.buildBatchGetContentWithFieldParam(ids, contentCoreType, memberID, withFields)
	resp, err := c.client.BatchGetContentWithField(ctx, param)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.GetContents() == nil {
		statsd.Increment(fmt.Sprintf(statsdContentProdLess, contentCoreType))
		return nil, fmt.Errorf("resp.contents is nil")
	}

	res := make(map[int64]*content_thrift.ContentWrapper, len(resp.GetContents()))
	for _, contentWrapper := range resp.GetContents() {
		if contentWrapper == nil || contentWrapper.Content == nil || contentWrapper.Content.ContentInfo == nil {
			log.Errorf(ctx, "[ContentProdClient] BatchGetContentWithField contentWrapper is nil, query type:%s ids: %v", contentCoreType, ids)
			statsd.Increment(fmt.Sprintf(statsdContentProdWrapperNil, contentCoreType))
			continue
		}
		contentID, parseErr := strconv.ParseInt(contentWrapper.Content.ContentInfo.OutID, 10, 64)
		if parseErr != nil && contentID == 0 {
			log.Errorf(ctx, "[ContentProdClient] BatchGetContentWithField outID to int fail, outID: %s, err:%v",
				contentWrapper.Content.ContentInfo.OutID, parseErr)
			statsd.Increment(fmt.Sprintf(statsdContentProdUnknownOutID, contentCoreType))
			continue
		}
		res[contentID] = contentWrapper
	}
	return res, nil
}

func (c *RPCClient) buildBatchGetContentWithFieldParam(ids []int64, contentCoreType string, memberID int64, withFields *content_thrift.WithFieds) *content_thrift.BatchGetContentWithFieldParam {
	outIDTypePairs := make([]*content_thrift.OutIDTypePair, 0, len(ids))
	for _, id := range ids {
		outIDTypePairs = append(outIDTypePairs, &content_thrift.OutIDTypePair{
			Type:  contentCoreType,
			OutID: strconv.FormatInt(id, 10),
		})
	}

	param := &content_thrift.BatchGetContentWithFieldParam{
		BizCode:     c.sceneCode,
		SceneCode:   c.sceneCode,
		ObjectInfos: outIDTypePairs,
		WithFields:  withFields,
	}
	if memberID != 0 {
		param.MemberID = thrift.Int64Ptr(memberID)
	}
	return param
}

func (c *RPCClient) batchGetContentProdAnswer(ctx context.Context, answerIDs []int64, memberID int64, needWithBody, needSortImage bool) (map[int64]*content_thrift.ContentWrapper, error) {
	withFields := c.buildWithFieldsForAnswer(needWithBody, needSortImage)
	return c.batchGetContentProd(ctx, answerIDs, "ANSWER", memberID, withFields)
}

func (c *RPCClient) buildWithFieldsForAnswer(needWithBody, needSortImage bool) *content_thrift.WithFieds {
	metaFields := &content_thrift.MetaFields{
		HasContentTitle:       thrift.BoolPtr(true),
		HasContentSummary:     thrift.BoolPtr(true),
		HasExtInfo:            thrift.BoolPtr(true),
		HasContentDetail:      thrift.BoolPtr(true),
		HasContentMediaDetail: thrift.BoolPtr(true),
		HasBizExtDetail:       thrift.BoolPtr(true),
		HasContentBody:        thrift.BoolPtr(needWithBody),
		HasBizExt:             thrift.BoolPtr(true),
		HasContentMark:        thrift.BoolPtr(true),
	}
	statisticsFields := &content_thrift.StatisticsFields{
		CommentCount:            thrift.BoolPtr(true),
		LikeCount:               thrift.BoolPtr(true),
		UpVoteCount:             thrift.BoolPtr(true),
		DownVoteCount:           thrift.BoolPtr(true),
		PlaincontentVoteUpCount: thrift.BoolPtr(true),
	}
	if needSortImage {
		metaFields.ContentMediaDetailParam = &content_thrift.ContentMediaDetailParam{
			ImageOffset:      thrift.Int32Ptr(ContentMediaDetailImageOffset),
			ImageLimit:       thrift.Int32Ptr(ContentMediaDetailImageLimit),
			ImageSortByLevel: thrift.BoolPtr(true),
		}
	}
	return &content_thrift.WithFieds{
		MetaFields:       metaFields,
		StatisticsFields: statisticsFields,
		RelationFields:   &content_thrift.RelationFields{},
	}
}

func (c *RPCClient) batchGetContentProdArticle(ctx context.Context, articleIDs []int64, memberID int64, needWithBody, needSortImage bool) (map[int64]*content_thrift.ContentWrapper, error) {
	withFields := c.buildWithFieldsForArticle(needWithBody, needSortImage)
	return c.batchGetContentProd(ctx, articleIDs, "ARTICLE", memberID, withFields)
}

func (c *RPCClient) buildWithFieldsForArticle(needWithBody, needSortImage bool) *content_thrift.WithFieds {
	metaFields := &content_thrift.MetaFields{
		HasContentTitle:       thrift.BoolPtr(true),
		HasContentSummary:     thrift.BoolPtr(true),
		HasExtInfo:            thrift.BoolPtr(true),
		HasContentDetail:      thrift.BoolPtr(true),
		HasContentMediaDetail: thrift.BoolPtr(true),
		HasBizExt:             thrift.BoolPtr(true),
		HasBizExtDetail:       thrift.BoolPtr(true),
		HasContentBody:        thrift.BoolPtr(needWithBody),
	}
	statisticsFields := &content_thrift.StatisticsFields{
		UpVoteCount:  thrift.BoolPtr(true),
		CommentCount: thrift.BoolPtr(true),
	}
	if needSortImage {
		metaFields.ContentMediaDetailParam = &content_thrift.ContentMediaDetailParam{
			ImageOffset:      thrift.Int32Ptr(ContentMediaDetailImageOffset),
			ImageLimit:       thrift.Int32Ptr(ContentMediaDetailImageLimit),
			ImageSortByLevel: thrift.BoolPtr(true),
		}
	}
	return &content_thrift.WithFieds{
		MetaFields:       metaFields,
		StatisticsFields: statisticsFields,
		RelationFields:   &content_thrift.RelationFields{},
	}
}

func (c *RPCClient) batchGetContentProdQuestion(ctx context.Context, questionIDs []int64, memberID int64, needWithBody, needSortImage bool) (map[int64]*content_thrift.ContentWrapper, error) {
	withFields := c.buildWithFieldsForQuestion(needWithBody)
	return c.batchGetContentProd(ctx, questionIDs, "QUESTION", 0, withFields)
}

func (c *RPCClient) buildWithFieldsForQuestion(needWithBody bool) *content_thrift.WithFieds {
	metaFields := &content_thrift.MetaFields{
		HasContentTitle:  thrift.BoolPtr(true),
		HasContentBody:   thrift.BoolPtr(needWithBody),
		HasExtInfo:       thrift.BoolPtr(true),
		HasContentDetail: thrift.BoolPtr(true),
		HasContentMark:   thrift.BoolPtr(true),
	}
	statisticsFields := &content_thrift.StatisticsFields{
		QuestionFollowerCount: thrift.BoolPtr(true),
		QuestionAnswerCount:   thrift.BoolPtr(true),
		CommentCount:          thrift.BoolPtr(true),
	}
	return &content_thrift.WithFieds{
		MetaFields:       metaFields,
		StatisticsFields: statisticsFields,
		RelationFields:   &content_thrift.RelationFields{},
	}
}

func (c *RPCClient) batchGetContentProdVideo(ctx context.Context, videoIDs []int64, memberID int64, needWithBody, needSortImage bool) (map[int64]*content_thrift.ContentWrapper, error) {
	withFields := c.buildWithFieldsForVideo(needWithBody)
	return c.batchGetContentProd(ctx, videoIDs, "ZVIDEO", memberID, withFields)
}

func (c *RPCClient) buildWithFieldsForVideo(needWithBody bool) *content_thrift.WithFieds {
	metaFields := &content_thrift.MetaFields{
		HasContentTitle:   thrift.BoolPtr(true),
		HasContentSummary: thrift.BoolPtr(true),
		HasExtInfo:        thrift.BoolPtr(true),
		HasContentDetail:  thrift.BoolPtr(true),
		HasBizExt:         thrift.BoolPtr(true),
		HasBizExtDetail:   thrift.BoolPtr(true),
		HasContentBody:    thrift.BoolPtr(needWithBody),
	}
	statisticsFields := &content_thrift.StatisticsFields{
		PlayCount:    thrift.BoolPtr(true),
		UpVoteCount:  thrift.BoolPtr(true),
		CommentCount: thrift.BoolPtr(true),
	}
	return &content_thrift.WithFieds{
		MetaFields:       metaFields,
		StatisticsFields: statisticsFields,
		RelationFields:   &content_thrift.RelationFields{},
	}
}

func (c *RPCClient) batchGetContentProdPin(ctx context.Context, pinIDs []int64, memberID int64, needWithBody, needSortImage bool) (map[int64]*content_thrift.ContentWrapper, error) {
	withFields := c.buildWithFieldsForPin(needWithBody)
	return c.batchGetContentProd(ctx, pinIDs, "PIN", memberID, withFields)
}

func (c *RPCClient) buildWithFieldsForPin(needWithBody bool) *content_thrift.WithFieds {
	metaFields := &content_thrift.MetaFields{
		HasContentTitle:   thrift.BoolPtr(true),
		HasContentSummary: thrift.BoolPtr(true),
		HasContentDetail:  thrift.BoolPtr(true),
		HasExtInfo:        thrift.BoolPtr(true),
		HasBizExtDetail:   thrift.BoolPtr(true),
		HasBizExt:         thrift.BoolPtr(true),
		HasContentMark:    thrift.BoolPtr(true),
		HasContentBody:    thrift.BoolPtr(needWithBody),
	}
	statisticsFields := &content_thrift.StatisticsFields{
		PlayCount:    thrift.BoolPtr(true),
		UpVoteCount:  thrift.BoolPtr(true),
		CommentCount: thrift.BoolPtr(true),
	}
	return &content_thrift.WithFieds{
		MetaFields:       metaFields,
		StatisticsFields: statisticsFields,
		RelationFields:   &content_thrift.RelationFields{},
	}
}

func paginateSlice(ids []int64, pageSize int) [][]int64 {
	if len(ids) == 0 {
		return nil
	}
	pages := make([][]int64, 0, (len(ids)+pageSize-1)/pageSize)
	for start := 0; start < len(ids); start += pageSize {
		end := start + pageSize
		if end > len(ids) {
			end = len(ids)
		}
		pages = append(pages, ids[start:end])
	}
	return pages
}
