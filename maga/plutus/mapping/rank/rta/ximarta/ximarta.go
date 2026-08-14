package ximarta

import (
	"bytes"
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"google.golang.org/protobuf/proto"

	xima_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/xima"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

type XimaRta struct {
	httpClient *httpclient.Client
	config     *XimaRtaConfig
}

func NewXimaRta(httpClient *httpclient.Client) *XimaRta {
	x := &XimaRta{httpClient: httpClient}
	if err := apollo.Monitoring[XimaRtaConfig](
		apollo.SSPConfig,
		apolloKeyXimaRtaConfig,
		apollo.ParseAsJSON[XimaRtaConfig],
		&x.config,
	); err != nil {
		log.Errorf(context.Background(), "[XimaRta] load apollo config fail: %v", err)
	}
	return x
}

func (x *XimaRta) Do(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItem *plutusContext.TokenItem,
) (*plutusContext.RtaResult, error) {
	cfg := x.config
	if cfg == nil {
		log.Errorf(ctx, "[XimaRta] apollo config not loaded")
		return nil, fmt.Errorf("xima apollo config nil")
	}

	req := x.constructRequest(cfg, requestCtx, user, tokenItem)
	if len(req.RtaIds) == 0 {
		advertiserIDs := make([]int64, 0, len(tokenItem.UserCampaigns))
		for id := range tokenItem.UserCampaigns {
			advertiserIDs = append(advertiserIDs, id)
		}
		log.Warnf(ctx, "[XimaRta] no rta_ids found for token %s, advertiserIDs=%v", tokenItem.Info.Token, advertiserIDs)
		return nil, fmt.Errorf("xima rta_ids empty")
	}

	if !hasDeviceID(req) {
		log.Warnf(ctx, "[XimaRta] no device id for os_type=%v, skip request", req.OsType)
		return nil, fmt.Errorf("xima no device id")
	}

	resp, code := x.post(ctx, req, tokenItem)
	return x.toResult(cfg, req, resp, tokenItem, code), nil
}

func (x *XimaRta) constructRequest(
	cfg *XimaRtaConfig,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItem *plutusContext.TokenItem,
) *xima_proto.Req {
	now := requestCtx.GetBizContext().Timestamp.UnixMilli()
	pvid := requestCtx.GetBizContext().PVID

	req := &xima_proto.Req{
		Id:          pvid,
		RequestTime: now,
		RtaIds:      collectRtaIDs(cfg, tokenItem),
		OsType:      constructOsType(requestCtx.GetBizContext().PlatformType),
		Channel:     cfg.Channel,
	}

	constructDeviceFields(user, req)

	req.Sign = sign(pvid, now, cfg.Channel, cfg.SecretKey)

	return req
}

func (x *XimaRta) post(ctx context.Context, req *xima_proto.Req, tokenItem *plutusContext.TokenItem) (*xima_proto.Resp, int64) {
	reqBytes, err := proto.Marshal(req)
	if err != nil || len(reqBytes) == 0 {
		log.Errorf(ctx, "[XimaRta] proto marshal fail: %v", err)
		return nil, plutusContext.ResponseCodeOtherError
	}

	resBytes, err := x.httpClient.Post(ctx, tokenItem.Info.BidURL, bytes.NewReader(reqBytes), constructHeader())
	if err != nil || len(resBytes) == 0 {
		log.Errorf(ctx, "[XimaRta] http post fail: %v", err)
		return nil, plutusContext.ResponseCodeOtherError
	}

	resp := &xima_proto.Resp{}
	if err = proto.Unmarshal(resBytes, resp); err != nil {
		log.Errorf(ctx, "[XimaRta] proto unmarshal fail: %v", err)
		return nil, plutusContext.ResponseCodeOtherError
	}

	if resp.Code != 0 {
		log.Errorf(ctx, "[XimaRta] resp code=%d message=%s", resp.Code, resp.Message)
		return nil, plutusContext.ResponseCodeOtherError
	}

	return resp, respCodeToInternal(resp)
}

func (x *XimaRta) toResult(
	cfg *XimaRtaConfig,
	req *xima_proto.Req,
	resp *xima_proto.Resp,
	tokenItem *plutusContext.TokenItem,
	code int64,
) *plutusContext.RtaResult {
	var bidCampaigns map[int64]map[int64]*plutusContext.BidStrategy
	if resp != nil && resp.Id == req.Id {
		bidCampaigns = constructBidCampaigns(cfg, resp, tokenItem)
	} else {

		bidCampaigns = tokenItem.UserCampaigns
		code = plutusContext.ResponseCodeOtherError
	}
	return &plutusContext.RtaResult{
		TokenItem:    tokenItem,
		Code:         code,
		BidCampaigns: bidCampaigns,
	}
}
