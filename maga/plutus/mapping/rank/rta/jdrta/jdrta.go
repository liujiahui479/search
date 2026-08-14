package jdrta

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skucategorydb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type JdRta struct {
	httpClient         *httpclient.Client
	skuCategoryRedisKV db.KV[skucategorydb.Key, string]
	skuCategoryMysqlKV db.KV[int64, []int64]
}

func NewJdRta(
	httpClient *httpclient.Client,
	skuCategoryRedisKV db.KV[skucategorydb.Key, string],
	skuCategoryMysqlKV db.KV[int64, []int64],
) *JdRta {
	res := &JdRta{
		httpClient:         httpClient,
		skuCategoryRedisKV: skuCategoryRedisKV,
		skuCategoryMysqlKV: skuCategoryMysqlKV,
	}
	return res
}

func (p *JdRta) Do(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	tokenItem *plutusContext.TokenItem,
) (*plutusContext.RtaResult, error) {

	deviceIDType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType
	if deviceIDType == plutusModel.DeviceIDTypeANDROIDID || deviceIDType == plutusModel.DeviceIDTypeCAID {
		return nil, fmt.Errorf("check jd: deviceType is android or caid")
	}

	req := p.constructRequest(ctx, requestCtx)
	resp := p.post(ctx, req, tokenItem)
	rtaResult := p.toResult(ctx, requestCtx, resp, tokenItem)

	return rtaResult, nil
}

func (p *JdRta) constructRequest(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
) map[string]string {
	deviceIDType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType
	deviceID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID
	return map[string]string{
		"appId":        JDRtaAppID,
		"deviceIdType": constructDeviceIDType(deviceIDType),
		"device":       constructDeviceID(deviceIDType, deviceID),
		"reqId":        requestCtx.GetBizContext().PVID,
		"dpa":          "1",
	}
}

func (p *JdRta) post(
	ctx context.Context,
	req map[string]string,
	tokenItem *plutusContext.TokenItem,
) *JDRTAResponse {

	header := constructHeader(JDRtaSecretKey, req)
	body := p.postForm(req)
	resBytes, err := p.httpClient.PostSafe(ctx, tokenItem.Info.BidURL, strings.NewReader(body), header)
	if err != nil {
		log.Errorf(ctx, "[JdRta] post error: %v", err)
		return nil
	}

	if len(resBytes) == 0 {
		log.Errorf(ctx, "[JdRta] resbytes len is 0")
		return nil
	}

	res := &JDRTAResponse{}
	if err = json.Unmarshal(resBytes, res); err != nil {
		log.Errorf(ctx, "[JdRta] unmarshal rtaResponse err: %v", err)
		return nil
	}
	return res
}

func (p *JdRta) postForm(reqMap map[string]string) string {
	data := url.Values{}
	for k, v := range reqMap {
		data.Add(k, v)
	}
	return data.Encode()
}

func (p *JdRta) toResult(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	resp *JDRTAResponse,
	tokenItem *plutusContext.TokenItem,
) *plutusContext.RtaResult {
	r := &plutusContext.RtaResult{
		TokenItem:    tokenItem,
		Code:         plutusContext.ResponseCodeRand,
		BidCampaigns: tokenItem.UserCampaigns,
		BidStrategys: tokenItem.Strategys,
	}

	if resp == nil {
		log.Errorf(ctx, "[JdRta] jd res is nil")
		r.BidStrategys = p.randStragety(ctx, requestCtx, tokenItem)
		return r
	}

	if resp.Code != JDResponseCodeOK {
		log.Errorf(ctx, "[JdRta] jd res status: %d, msg: %s", resp.Code, resp.Msg)
		r.BidStrategys = p.randStragety(ctx, requestCtx, tokenItem)
		return r
	}

	if resp.Content == nil {
		log.Errorf(ctx, "[JdRta] jd res content is nil, code: %d, msg: %s", resp.Code, resp.Msg)
		r.Code = plutusContext.ResponseCodeNone
		r.BidStrategys = nil
		return r
	}

	switch resp.Content.Status {
	case JDResponseStatusBid:
		r.Code = plutusContext.ResponseCodePart
		strategySkus, strategyBids, strategyIDs := constructBidStrategys(resp.Content.Infos)

		r.BidStrategys = strategyIDs
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategyBids = strategyBids
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategySkus = strategySkus
	case JDResponseStatusNotBid:
		r.Code = plutusContext.ResponseCodeNone
		r.BidStrategys = nil
	default:
		r.Code = plutusContext.ResponseCodeRand
		r.BidStrategys = p.randStragety(ctx, requestCtx, tokenItem)

	}
	r.Code = plutusContext.ResponseCodePart

	return r
}

func (p *JdRta) randStragety(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	tokenItem *plutusContext.TokenItem,
) map[int64]struct{} {
	cnt := 0
	strategySkus := make(map[int64]string)
	strategyIDs := make(map[int64]struct{})
	for _, ad := range tokenItem.DPAAds {
		if cnt > randCategoryMax {
			break
		}
		if ad == nil {
			continue
		}

		indexAd := plutusModel.GetIndexAd(ctx, ad)
		oriCategoryID := indexAd.GetCategoryID()
		subCategoryID := indexAd.GetSubCategoryID()
		thirdCategoryID := indexAd.GetThirdCategoryID()
		strategyID := plutusModel.GetIndexAd(ctx, ad).GetStrategyID()
		categoryID := p.randCategory(ctx, oriCategoryID, subCategoryID, thirdCategoryID)
		if categoryID == 0 {
			continue
		}
		skuID, err := p.skuCategoryRedisKV.Get(ctx, skucategorydb.Key{
			CommodityLibrary: JDCommodityLibrary,
			CategoryID:       categoryID,
		})
		if err != nil {
			continue
		}

		strategySkus[strategyID] = skuID
		strategyIDs[strategyID] = struct{}{}
		cnt++
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategySkus = strategySkus
	return strategyIDs
}

func (p *JdRta) randCategory(ctx context.Context, categoryID, subCategoryID, thirdCategoryID int64) int64 {
	if thirdCategoryID > 0 {
		return thirdCategoryID
	}
	if subCategoryID > 0 {
		return p.randSkuCategory(ctx, subCategoryID)
	}
	if categoryID > 0 {
		return p.randSkuCategory(ctx, categoryID)
	}

	return p.randSkuCategory(ctx, 0)
}

func (p *JdRta) randSkuCategory(ctx context.Context, categoryID int64) int64 {
	count := 0
	for {
		subCategorys, err := p.skuCategoryMysqlKV.Get(ctx, categoryID)

		if err != nil || len(subCategorys) == 0 {
			return categoryID
		}
		if len(subCategorys) > 0 {
			categoryID = subCategorys[rand.Intn(len(subCategorys))]
		}

		count++
		if count >= skuCategoryLoopExitNum {
			return 0
		}
	}
}
