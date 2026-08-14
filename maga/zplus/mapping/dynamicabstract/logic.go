package dynamicabstract

import (
	"context"
	"fmt"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/rpc/dynamicabstract"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	content_thrift "git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
	"git.in.zhihu.com/pb-go/zsearch-proto/relevance"

	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

// @TYPE: mapping
type Logic struct {
	ContentProdBatchKV       db.BatchKV[model.FrameUniqueID, *content_thrift.ContentWrapper] `inject:"contentProdBatchKV"`
	DynamicAbstractRPCClient *dynamicabstract.RPCClient                                      `inject:"dynamicAbstractRPCClient"`
}

func (l *Logic) ProcessMapping(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) error {
	if len(items) == 0 {
		return nil
	}

	query, queryProfileBytes := l.buildQueryContext(ctx, requestCtx)
	_, _, keys := l.buildInputDocs(items)
	if len(keys) == 0 {
		return nil
	}

	contentMap, err := l.ContentProdBatchKV.Get(ctx, keys)
	if err != nil {
		log.Errorf(ctx, "DynamicAbstractLogic get content from kv failed: %v", err)
		return err
	}

	queryCtx := &relevance.QueryContext{
		Query:             query,
		QueryProfileBytes: queryProfileBytes,
	}

	fn := func(pageItems []*model.FrameItem) {
		l.processPage(ctx, queryCtx, contentMap, pageItems)
	}

	pageSize := config.GetIntByNamespace("application", "dynamic_abstract_page_size", 64)
	slices.PaginateWithoutRet(items, pageSize, fn)
	return nil
}

func (l *Logic) processPage(
	ctx context.Context,
	queryCtx *relevance.QueryContext,
	contentMap map[model.FrameUniqueID]*content_thrift.ContentWrapper,
	pageItems []*model.FrameItem,
) {
	docs := make([]*relevance.DocInput, 0, len(pageItems))
	pageItemMap := make(map[string][]*zplusItem.Item, len(pageItems))

	maxRunes := config.GetIntByNamespace("application", "dynamic_abstract_max_runes", 2800)
	for _, item := range pageItems {
		bizItem := zplusItem.ZplusItem3(item)
		key := model.FrameUniqueID{Id: bizItem.DocID.Id, DocType: bizItem.DocID.DocType}
		docKey := l.buildDocKey(key)
		contentText := l.extractContentBody(contentMap[key])
		if contentText == "" {
			continue
		}
		docs = append(docs, &relevance.DocInput{
			DocKey:  docKey,
			Content: l.truncateContent(contentText, maxRunes),
		})
		pageItemMap[docKey] = append(pageItemMap[docKey], bizItem)
	}
	if len(docs) == 0 {
		return
	}
	resp, err := l.DynamicAbstractRPCClient.BatchGetDynamicAbstract(ctx, &relevance.BatchGetDynamicAbstractRequest{
		Query: queryCtx,
		Docs:  docs,
	})
	if err != nil {
		log.Errorf(ctx, "DynamicAbstractLogic batch get dynamic abstract failed: %v", err)
		return
	}

	for docKey, docOutput := range resp.GetDocs() {
		if docOutput == nil {
			continue
		}
		for _, item := range pageItemMap[docKey] {
			item.DynamicAbstract = docOutput.GetContentAbstract()
		}
	}
}

type docKeyInput struct {
	key    model.FrameUniqueID
	docKey string
}

func (l *Logic) buildQueryContext(ctx context.Context, requestCtx *model.FrameRequestContext) (string, []byte) {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	if bizContext == nil || bizContext.Features == nil || bizContext.Features.QueryInfo == nil {
		return "", nil
	}

	queryInfo := bizContext.Features.QueryInfo
	query := queryInfo.Query

	return query, queryInfo.KeXinQueryProfileBytes
}

func (l *Logic) buildInputDocs(items []*model.FrameItem) ([]docKeyInput, map[string][]*zplusItem.Item, []model.FrameUniqueID) {
	docs := make([]docKeyInput, 0, len(items))
	itemMap := make(map[string][]*zplusItem.Item, len(items))
	keySet := make(map[model.FrameUniqueID]struct{}, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		key := model.FrameUniqueID{
			Id:      bizItem.DocID.Id,
			DocType: bizItem.DocID.DocType,
		}
		docKey := l.buildDocKey(key)
		docs = append(docs, docKeyInput{key: key, docKey: docKey})
		itemMap[docKey] = append(itemMap[docKey], bizItem)
		keySet[key] = struct{}{}
	}

	keys := make([]model.FrameUniqueID, 0, len(keySet))
	for key := range keySet {
		keys = append(keys, key)
	}
	return docs, itemMap, keys
}

func (l *Logic) buildDocKey(key model.FrameUniqueID) string {
	return fmt.Sprintf("%d_%d", key.DocType, key.Id)
}

func (l *Logic) truncateContent(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes])
}

func (l *Logic) extractContentBody(contentWrapper *content_thrift.ContentWrapper) string {
	if contentWrapper == nil || contentWrapper.Content == nil || contentWrapper.Content.ContentInfo == nil {
		return ""
	}
	contentInfo := contentWrapper.Content.ContentInfo
	if contentInfo.ContentBody == nil {
		return ""
	}
	return contentInfo.ContentBody.GetBody()
}
