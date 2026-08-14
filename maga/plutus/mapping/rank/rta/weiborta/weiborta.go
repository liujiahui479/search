package weiborta

import (
	"bytes"
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"google.golang.org/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/gen-go/weibo"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

type WeiboRta struct {
	httpClient *httpclient.Client
}

func NewWeiboRta(httpClient *httpclient.Client) *WeiboRta {
	return &WeiboRta{
		httpClient: httpClient,
	}
}

func (p *WeiboRta) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, tokenItem *plutusContext.TokenItem) (*plutusContext.RtaResult, error) {
	req := p.constructRequest(requestCtx, user, tokenItem)
	resp := p.post(ctx, req, tokenItem)
	rtaResult := p.toResult(ctx, resp, tokenItem)
	return rtaResult, nil
}

func (p *WeiboRta) constructRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser, tokenItem *plutusContext.TokenItem) *weibo.Request {
	return &weibo.Request{
		RequestId:  requestCtx.GetBizContext().PVID,
		AccountIds: p.constructAccounts(tokenItem),
		OsType:     p.constructOS(requestCtx.GetBizContext().PlatformType),
		Device:     p.constructDevice(requestCtx, user),
	}
}

func (p *WeiboRta) post(ctx context.Context, req *weibo.Request, tokenItem *plutusContext.TokenItem) *weibo.Response {
	reqBytes, err := proto.Marshal(req)
	if err != nil {
		log.Errorf(ctx, "[WeiboRta] proto marshal:%+v fail error: %v", req, err)
		return nil
	}
	resBytes, err := p.httpClient.PostSafe(ctx, tokenItem.Info.BidURL, bytes.NewReader(reqBytes), p.constructHeader())
	if err != nil {
		log.Errorf(ctx, "[WeiboRta] post error: %v", err)
		return nil
	}
	if len(resBytes) == 0 {
		log.Errorf(ctx, "[WeiboRta] resbytes len is 0")
		return nil
	}
	res := &weibo.Response{}
	if err = proto.Unmarshal(resBytes, res); err != nil {
		log.Errorf(ctx, "[WeiboRta] unmarshal rtaResponse err: %v", err)
		return nil
	}
	return res
}

func (p *WeiboRta) toResult(ctx context.Context, resp *weibo.Response, tokenItem *plutusContext.TokenItem) *plutusContext.RtaResult {
	r := &plutusContext.RtaResult{
		TokenItem:    tokenItem,
		Code:         plutusContext.ResponseCodeOtherError,
		BidCampaigns: nil,
	}

	if resp == nil {
		log.Errorf(ctx, "[WeiboRta] weibo res is nil")
		return r
	}
	switch resp.GetStatusCode() {
	case WeiboStatusAllBid:
		if len(resp.AccountIds) == 0 {
			r.Code = plutusContext.ResponseCodeAll
			r.BidCampaigns = tokenItem.UserCampaigns
			return r
		}
		r.BidCampaigns = p.constructBidCampaigns(resp.AccountIds, tokenItem)
		if len(r.BidCampaigns) == len(tokenItem.UserCampaigns) {
			r.Code = plutusContext.ResponseCodeAll
		} else {
			r.Code = plutusContext.ResponseCodePart
		}
	case WeiboStatusNoBid:
		r.Code = plutusContext.ResponseCodeNone
	default:
		log.Errorf(ctx, "[WeiboRta] weibo res status_code: %d", resp.GetStatusCode())
	}
	return r
}
