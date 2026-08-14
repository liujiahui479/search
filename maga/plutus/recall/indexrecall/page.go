package indexrecall

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/zrec/zrec-framework/pkg/tools/apollo"

	adindex_thrift "git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
)

const (
	RecallPageSize = "RECALL_PAGE_SIZE"
)

func (r *RecallIndexLogic) getIndexResp(ctx context.Context, requestCtx *model.FrameRequestContext, req *adindex_thrift.Request) (users, ads, bottoms []*model.FrameItem) {
	var indexResult *adindex_thrift.Result_
	indexPage := apollo.GetInt64("index_page", 0)
	if indexPage == 0 {
		indexResult = r.get(ctx, requestCtx, req)
	} else {
		indexResult = r.getByPage(ctx, requestCtx, req, indexPage)
	}

	return r.convertItems(ctx, requestCtx, indexResult)
}

func (r *RecallIndexLogic) get(ctx context.Context, requestCtx *model.FrameRequestContext, req *adindex_thrift.Request) *adindex_thrift.Result_ {
	indexClient := r.Index
	if zone.IsSpecialZone(requestCtx.GetBizContext().ZoneID) {
		indexClient = r.SSPADIndex
	}
	indexResponse, err := indexClient.GetIds(ctx, req)
	if err != nil {
		log.Errorf(ctx, "[RecallIndexLogic] get adindex fail, error: %v", err)
		return nil
	}

	if indexResponse == nil {
		return nil
	}

	return indexResponse
}

func (r *RecallIndexLogic) getByPage(ctx context.Context, requestCtx *model.FrameRequestContext, req *adindex_thrift.Request, indexPage int64) *adindex_thrift.Result_ {
	indexResults := PaginateWithIdx(req, int(indexPage), func(i int, t *adindex_thrift.Request) *adindex_thrift.Result_ {
		var pageReq *adindex_thrift.Request
		if i == 0 {
			pageReq = req
		} else {
			pageReq = adindex_thrift.NewRequest()
			*pageReq = *req
		}

		pageReq.IndexPage = typeconv.ToPointer(int64(i))
		return r.get(ctx, requestCtx, pageReq)
	})

	return r.mergeResult(indexResults)
}

func (r *RecallIndexLogic) mergeResult(results []*adindex_thrift.Result_) *adindex_thrift.Result_ {
	var result *adindex_thrift.Result_
	for _, res := range results {
		if res == nil {
			continue
		}

		if result == nil {
			result = res
			continue
		}

		result.Ads = r.mergeAd(result.Ads, res.Ads)
		result.Bottom = r.mergeAd(result.Bottom, res.Bottom)
		result.User = r.mergeAd(result.User, res.User)
	}
	return result
}

func (r *RecallIndexLogic) convertItems(ctx context.Context, requestCtx *model.FrameRequestContext, indexResult *adindex_thrift.Result_) (users, ads, bottoms []*model.FrameItem) {
	zoneID := requestCtx.GetBizContext().ZoneID
	recallPageSize := config.GetInt(RecallPageSize, text.N100)

	if indexResult == nil {
		return users, ads, bottoms
	}

	if len(indexResult.User) > 0 {
		users = PaginateMapWithRet(indexResult.User, recallPageSize, func(m map[int64]*adindex_thrift.Ad) []*model.FrameItem {
			return r.convertAds(ctx, requestCtx, m, RecallTypeUser)
		})
	}

	if !zone.IsNuwaFamily(zoneID) {
		if len(indexResult.Ads) > 0 {
			ads = PaginateMapWithRet(indexResult.Ads, recallPageSize, func(m map[int64]*adindex_thrift.Ad) []*model.FrameItem {
				return r.convertAds(ctx, requestCtx, m, RecallTypeAds)
			})
		}

		if len(indexResult.Bottom) > 0 {
			bottoms = r.convertAds(ctx, requestCtx, indexResult.Bottom, RecallTypeBottom)
		}
	}
	return users, ads, bottoms
}

func (r *RecallIndexLogic) mergeAd(dst, src map[int64]*adindex_thrift.Ad) map[int64]*adindex_thrift.Ad {
	if len(dst) == 0 {
		return src
	}

	if len(src) == 0 {
		return dst
	}

	for k, v := range src {
		ad, ok := dst[k]
		if !ok {
			dst[k] = v
			continue
		}
		ad.Creatives = append(ad.Creatives, v.Creatives...)
		ad.CreativeID = append(ad.CreativeID, v.CreativeID...)
	}

	return dst
}
