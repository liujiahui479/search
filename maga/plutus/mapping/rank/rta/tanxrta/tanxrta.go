package tanxrta

import (
	"bytes"
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/gen-go/tanx"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/gogo/protobuf/proto"
)

type TanxRta struct {
	httpClient *httpclient.Client
}

func NewTanxRta(
	httpClient *httpclient.Client,
) *TanxRta {
	res := &TanxRta{
		httpClient: httpClient,
	}
	return res
}

func (p *TanxRta) Do(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	tokenItem *plutusContext.TokenItem,
) (*plutusContext.RtaResult, error) {
	req := p.constructRequest(ctx, requestCtx, tokenItem)
	resp := p.post(ctx, req, tokenItem)
	rtaResult := p.toResult(ctx, req, resp, tokenItem)

	return rtaResult, nil
}

func (p *TanxRta) constructRequest(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	tokenItem *plutusContext.TokenItem,
) *tanx.RtaRequest {
	platformType := requestCtx.GetBizContext().PlatformType
	return &tanx.RtaRequest{
		Version:  typeconv.ToPointer(TanxProtocolVersion),
		Id:       typeconv.ToPointer(requestCtx.GetBizContext().PVID),
		Pid:      constructPid(platformType),
		RtaIds:   nil,
		Accounts: constructAccounts(tokenItem),
		Device:   p.constructDevice(ctx, requestCtx),
	}
}

func (p *TanxRta) constructDevice(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
) *tanx.RtaRequest_Device {
	device := &tanx.RtaRequest_Device{}
	device.Ip = typeconv.ToPointer(requestCtx.GetBizContext().UserIP)
	device.OsType = constructOS(requestCtx.GetBizContext().PlatformType)
	device.ImeiMd5, device.OaidMd5, device.IdfaMd5 = constructDeviceIDType(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID)
	return device
}

func (p *TanxRta) post(
	ctx context.Context,
	req *tanx.RtaRequest,
	tokenItem *plutusContext.TokenItem,
) *tanx.RtaResponse {
	reqBytes, err := proto.Marshal(req)
	if err != nil {
		log.Errorf(ctx, "[TanxRta] proto marshal:%+v fail error: %v", req, err)
		return nil
	}
	resBytes, err := p.httpClient.PostSafe(ctx, tokenItem.Info.BidURL, bytes.NewReader(reqBytes), constructHeader())
	if err != nil {
		log.Errorf(ctx, "[TanxRta] post error: %v", err)
		return nil
	}

	if len(resBytes) == 0 {
		log.Errorf(ctx, "[TanxRta] resbytes len is 0")
		return nil
	}

	res := &tanx.RtaResponse{}
	if err = proto.Unmarshal(resBytes, res); err != nil {
		log.Errorf(ctx, "[TanxRta] unmarshal rtaResponse err: %v", err)
		return nil
	}
	return res
}

func (p *TanxRta) toResult(
	ctx context.Context,
	req *tanx.RtaRequest,
	resp *tanx.RtaResponse,
	tokenItem *plutusContext.TokenItem,
) *plutusContext.RtaResult {
	r := &plutusContext.RtaResult{
		TokenItem:    tokenItem,
		Code:         plutusContext.ResponseCodeOtherError,
		BidCampaigns: nil,
	}

	if resp == nil {
		log.Errorf(ctx, "[TanxRta] tanx res is nil")
		return r
	}

	if req.GetId() != resp.GetId() {
		log.Errorf(ctx, "[TanxRta] tanx req id: %s, res id: %s", req.GetId(), resp.GetId())
		return r
	}

	if resp.GetStatus() != TanxStatusOK {
		log.Errorf(ctx, "[TanxRta] tanx res status: %d, msg: %s", resp.GetStatus(), resp.GetMsg())
		return r
	}

	if len(resp.Accounts) == 0 {

		r.Code = plutusContext.ResponseCodeNone

		return r
	}

	r.Code = plutusContext.ResponseCodePart
	r.BidCampaigns = constructBidCampaigns(resp.Accounts, tokenItem)

	return r
}
