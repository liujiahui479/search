package zhihurta

import (
	"bytes"
	"context"
	"math/rand"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"github.com/chenyanchen/db"
	"google.golang.org/protobuf/proto"

	rta_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/rta"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/zonedb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type ZhihuRta struct {
	httpClient *httpclient.Client
	zoneKV     db.KV[int64, *zonedb.Zone]
}

func NewZhihuRta(httpClient *httpclient.Client, zoneKV db.KV[int64, *zonedb.Zone]) *ZhihuRta {
	res := &ZhihuRta{
		httpClient: httpClient,
		zoneKV:     zoneKV,
	}
	return res
}

func (p *ZhihuRta) Do(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItem *plutusContext.TokenItem,
) (*plutusContext.RtaResult, error) {
	req := p.constructRequest(ctx, requestCtx, user, tokenItem)
	resp, code := p.post(ctx, req, tokenItem)
	rtaResult := p.toResult(req, resp, tokenItem, code)
	return rtaResult, nil
}

func (p *ZhihuRta) constructRequest(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, tokenItem *plutusContext.TokenItem) *rta_proto.Request {
	req := &rta_proto.Request{
		RequestId: requestCtx.GetBizContext().PVID,
		Os:        constructRequestOS(requestCtx.GetBizContext().PlatformType),
		DidType:   constructRequestDidType(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType),
		Did:       constructRequestDid(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID),
		Token:     tokenItem.Info.Token,
		Bids:      constructBids(tokenItem.UserCampaigns),
	}
	if req.DidType == rta_proto.DidType_CAID {
		req.Caids = constructRequestCaids(user.GetBizUser().DeviceInfo.CAIDs)
	}
	isFillExt := false
	for _, field := range tokenItem.Info.Fields {
		switch field {
		case FieldZone:
			req.ZoneId = constructRequestZone(requestCtx.GetBizContext().ZoneID)
		case FieldAge:
			req.Age = user.GetBizUser().Age
		case FieldGender:
			req.Gender = constructGender(int64(user.GetBizUser().Gender))
		case FieldIP:
			req.Ip = requestCtx.GetBizContext().UserIP
		case FieldLBS:

			req.Lat = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Latitude
			req.Lon = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Longitude
		case FieldExtMediaAPPName, FieldExtADSiteName, FieldExtUnionSite, FieldExtFlowType:
			isFillExt = true
		default:
			log.Errorf(ctx, "[ZhihuRta] field:%+v not support", field)
		}
	}
	if isFillExt {
		req.Ext = p.constructRequestExt(ctx, tokenItem.Info.Fields, requestCtx.GetBizContext().ZoneID)
		if rand.Intn(100) <= 1 {
			log.Warnf(ctx, "zhihu RTA request isFillExt %s", json.StructureToJSONString(req))
		}
	}
	return req
}

func (p *ZhihuRta) constructRequestExt(ctx context.Context, fields []string, zoneID int64) *rta_proto.Ext {
	zoneInfo, _ := p.zoneKV.Get(ctx, zoneID)
	if zoneInfo == nil {
		log.Errorf(context.Background(), "[ZhihuRta] ext zoneinfo nil:%d ", zoneID)
		return nil
	}
	zoneName := zoneInfo.ZoneName
	if zoneInfo.ID == zone.AdZoneZhiMengFeed {
		zoneName = "知乎详情页中插广告"
	}
	ext := &rta_proto.Ext{}
	for _, field := range fields {
		switch field {
		case FieldExtMediaAPPName:
			ext.MediaAppName = "知乎"
		case FieldExtADSiteName:
			ext.AdSiteName = zoneName
		case FieldExtUnionSite:
			ext.UnionSite = zoneID
		case FieldExtFlowType:
			ext.FlowType = "站内"
		}
	}
	return ext
}

func (p *ZhihuRta) post(ctx context.Context, req *rta_proto.Request, tokenItem *plutusContext.TokenItem) (*rta_proto.Response, int64) {
	reqBytes, err := proto.Marshal(req)
	if err != nil {
		log.Errorf(ctx, "[ZhihuRta] proto marshal:%+v fail error: %v", req, err)
		return nil, plutusContext.ResponseCodeOtherError
	}
	if len(reqBytes) == 0 {
		log.Errorf(ctx, "[ZhihuRta] proto marshal:%+v fail error: %v", req, err)
		return nil, plutusContext.ResponseCodeOtherError

	}
	header := constructHeader()
	resBytes, err := p.httpClient.Post(ctx, tokenItem.Info.BidURL, bytes.NewReader(reqBytes), header)
	if err != nil {
		log.Errorf(ctx, "[ZhihuRta] post error: %v", err)
		return nil, plutusContext.ResponseCodeOtherError
	}

	if len(resBytes) == 0 {
		log.Errorf(ctx, "[ZhihuRta] resbytes len is 0")
		return nil, plutusContext.ResponseCodeOtherError
	}

	res := &rta_proto.Response{}
	if err = proto.Unmarshal(resBytes, res); err != nil {
		log.Errorf(ctx, "[ZhihuRta] unmarshal rtaResponse err: %v", err)
		return nil, plutusContext.ResponseCodeOtherError
	}

	rtaLog := false
	if tokenItem.Info.Token == config.GetString("rta_log", "") && rand.Intn(10000) == 0 {
		rtaLog = true
	}
	if rtaLog {
		go func() {
			reqJson, _ := json.Marshal(req)
			respJson, _ := json.Marshal(res)
			log.Errorf(ctx, "zhihu RTA request: %s, response: %s", string(reqJson), string(respJson))
		}()
	}
	return res, res.Code
}

func (p *ZhihuRta) toResult(req *rta_proto.Request, resp *rta_proto.Response, tokenItem *plutusContext.TokenItem, code int64) *plutusContext.RtaResult {
	var bidCampaigns map[int64]map[int64]*plutusContext.BidStrategy
	if resp != nil && resp.RequestId == req.RequestId && resp.Token == req.Token {
		bidCampaigns = constructResponseToMap(resp, tokenItem.UserCampaigns)
	} else {
		bidCampaigns = tokenItem.UserCampaigns
	}

	return &plutusContext.RtaResult{
		TokenItem:    tokenItem,
		Code:         code,
		BidCampaigns: bidCampaigns,
	}
}
