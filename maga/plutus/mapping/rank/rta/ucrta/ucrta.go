package ucrta

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type UCRta struct {
	httpClient *httpclient.Client
	config     *UCRtaConfig
}

func NewUCRta(httpClient *httpclient.Client) *UCRta {
	u := &UCRta{httpClient: httpClient}
	if err := apollo.Monitoring[UCRtaConfig](
		apollo.SSPConfig,
		apolloKeyUCRtaConfig,
		apollo.ParseAsJSON[UCRtaConfig],
		&u.config,
	); err != nil {
		log.Errorf(context.Background(), "[UCRta] load apollo config fail: %v", err)
	}
	return u
}

func (u *UCRta) Do(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItem *plutusContext.TokenItem,
) (*plutusContext.RtaResult, error) {
	cfg := u.config
	if cfg == nil {
		return nil, fmt.Errorf("[UCRta] apollo config not loaded")
	}

	pCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	var deviceInfo *modelUser.DeviceInfo
	if user != nil && user.GetBizUser() != nil {
		deviceInfo = user.GetBizUser().DeviceInfo
	}

	paramName, paramValue := deviceIDParam(
		requestCtx.GetBizContext().PlatformType,
		pCtx.DeviceIDType,
		pCtx.DeviceID,
		deviceInfo,
	)
	if paramName == "" {
		return nil, fmt.Errorf("[UCRta] no available device id for platform=%d",
			requestCtx.GetBizContext().PlatformType)
	}

	requestURL := buildRequestURL(
		tokenItem.Info.BidURL,
		cfg.Channel,
		paramName,
		paramValue,
		cfg.Secret,
		requestCtx.GetBizContext().Timestamp.Unix(),
	)

	resp, code := u.get(ctx, requestURL)
	return u.toResult(cfg, resp, tokenItem, code), nil
}

func (u *UCRta) get(ctx context.Context, requestURL string) (*UCRtaResponse, int64) {
	resBytes, err := u.httpClient.Get(ctx, requestURL, nil)
	if err != nil {
		log.Errorf(ctx, "[UCRta] http get fail: url=%s err=%v", requestURL, err)
		return nil, plutusContext.ResponseCodeOtherError
	}
	if len(resBytes) == 0 {
		log.Errorf(ctx, "[UCRta] empty response: url=%s", requestURL)
		return nil, plutusContext.ResponseCodeOtherError
	}

	resp := &UCRtaResponse{}
	if err = json.Unmarshal(resBytes, resp); err != nil {
		log.Errorf(ctx, "[UCRta] json unmarshal fail: %v body=%s", err, string(resBytes))
		return nil, plutusContext.ResponseCodeOtherError
	}

	if resp.Code != ucResponseCodeOK {
		log.Errorf(ctx, "[UCRta] error response: code=%d msg=%s requestId=%s", resp.Code, resp.Msg, resp.RequestID)
		return nil, plutusContext.ResponseCodeOtherError
	}

	if unknown := unknownTasks(resp.Tasks); len(unknown) > 0 {
		log.Warnf(ctx, "[UCRta] unknown tasks=%v requestId=%s", unknown, resp.RequestID)
	}

	return resp, internalCode(resp)
}

func (u *UCRta) toResult(
	cfg *UCRtaConfig,
	resp *UCRtaResponse,
	tokenItem *plutusContext.TokenItem,
	code int64,
) *plutusContext.RtaResult {
	r := &plutusContext.RtaResult{
		TokenItem: tokenItem,
		Code:      code,
	}
	if resp != nil {
		r.BidCampaigns = constructBidCampaigns(cfg, resp.Tasks, tokenItem)

		if r.Code == plutusContext.ResponseCodeAll && len(r.BidCampaigns) == 0 {
			r.Code = plutusContext.ResponseCodeNone
		}
	}
	return r
}

func internalCode(resp *UCRtaResponse) int64 {
	if resp.Code != ucResponseCodeOK {
		return plutusContext.ResponseCodeOtherError
	}
	if len(resp.Tasks) == 0 {
		return plutusContext.ResponseCodeNone
	}
	return plutusContext.ResponseCodeAll
}
