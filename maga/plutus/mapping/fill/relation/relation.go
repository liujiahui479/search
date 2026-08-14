package relation

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	context2 "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/thrift-go/search_rel_thrift"
)

type RelationScore struct {
	Service  search_rel_thrift.RelService `inject:"queryRelationService"`
	PageSize int                          `option:"pageSize"`
}

const queryMaxLen = 30
const productLimit = 5

func (r RelationScore) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if requestCtx.GetBizContext().ZoneID != zone.AdZoneAppSearchPage {
		return nil
	}
	itemsAfterProductLimit := items
	if config.GetString("relation_product_limit", "false") == "true" {
		itemsAfterProductLimit = r.productLimit(items)
	}
	request := r.buildRequest(context2.PlutusContext(requestCtx.GetBizContext().Pandora).SearchQuery, itemsAfterProductLimit)
	score, err := r.Service.Score(ctx, request)
	if err != nil {
		log.Errorf(ctx, "relation service score err:%v", err)
		return err
	}
	if score == nil || len(itemsAfterProductLimit) != len(score.Rels) {
		log.Errorf(ctx, "relation service score len err:%v", len(itemsAfterProductLimit))
		return err
	}
	for idx, item := range itemsAfterProductLimit {
		plutusItem.GetPlutusItem(item).RelationScore = score.Rels[idx]
	}
	return nil
}

func (r RelationScore) productLimit(items []*model.FrameItem) []*model.FrameItem {
	var productSet = make(map[int64]int, len(items))
	itemsAfterProductLimit := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		uuid := plutusItem.GetPlutusItem(item).IndexAd.GetProductUUID()
		if productSet[uuid] >= productLimit {
			continue
		}
		productSet[uuid]++
		itemsAfterProductLimit = append(itemsAfterProductLimit, item)
	}
	return itemsAfterProductLimit
}

func (r RelationScore) buildRequest(query string, items []*model.FrameItem) *search_rel_thrift.RelRequest {
	if len([]rune(query)) > queryMaxLen {
		query = string([]rune(query)[:queryMaxLen])
	}
	request := &search_rel_thrift.RelRequest{}
	request.Model = search_rel_thrift.Model_BERT_DISTIL_V3
	request.QueryRaw = &query
	request.QueryWords = nil

	titleRawList := make([]string, 0, len(items))
	for _, item := range items {

		titleRawList = append(titleRawList, plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.NewAssetStruct.Title)
	}
	request.DocsRaw = titleRawList
	return request
}
