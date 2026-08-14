package zhihu

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/rta/contract"
	zhrtapb "git.in.zhihu.com/one-rpc-go/protobuf-zh_rta/ad-engine/zh_rta"

	"github.com/duke-git/lancet/slice"
)

const (
	responseCodeNone = 0
	responseCodeAll  = 1
	responseCodePart = 2
)

type CallResult struct {
	Request    *zhrtapb.Request
	HTTPResp   *zhrtapb.Response
	HTTPErr    error
	HTTPStatus int
}

type Handler struct {
	client *Client
}

func NewHandler(client *Client) *Handler {
	if client == nil {
		client = NewClient()
	}
	return &Handler{client: client}
}

func (h *Handler) IsReqRta(param *contract.HandleParam) bool {
	if param.Platform != contract.PlatformTypeAndroid && param.Platform != contract.PlatformTypeIOS {
		return false
	}
	if param.Did == "" {
		return false
	}
	return slice.Contain([]contract.DidType{
		contract.DidTypeIDFA,
		contract.DidTypeIMEI,
		contract.DidTypeOAID,
		contract.DidTypeAndroidID,
		contract.DidTypeCAID,
	}, param.DidType)
}

func (h *Handler) NotAvailableDeliverRule(info *rtadb.RTAInfo) int {
	if info == nil || info.Status == 0 {
		return contract.NotAvailableDeliverNo
	}
	return contract.NotAvailableDeliverYes
}

func (h *Handler) Handle(ctx context.Context, param *contract.HandleParam, rtaAdvs *contract.RtaInfoAdvertisers) *contract.HandlerResponse {
	req := h.buildRequest(param, rtaAdvs)
	resp, status, err := h.client.PostProtobuf(ctx, rtaAdvs.RtaInfo.BidURL, req)
	h.statsdErr(err, status)
	incrementTokenMetric(rtaAdvs.RtaInfo.Token, "request")
	if err != nil {
		incrementTokenMetric(rtaAdvs.RtaInfo.Token, fmt.Sprintf("error_%d", h.errCode(err, status)))
	} else if resp != nil {
		incrementTokenMetric(rtaAdvs.RtaInfo.Token, fmt.Sprintf("code_%d", resp.GetCode()))
	}
	return &contract.HandlerResponse{
		ProtoTyp: rtaAdvs.ProtocolType,
		HandlerResp: &CallResult{
			Request:    req,
			HTTPResp:   resp,
			HTTPErr:    err,
			HTTPStatus: status,
		},
	}
}

func (h *Handler) buildRequest(param *contract.HandleParam, rtaAdvs *contract.RtaInfoAdvertisers) *zhrtapb.Request {
	rtaInfo := rtaAdvs.RtaInfo
	return &zhrtapb.Request{
		RequestId: param.RequestID,
		Os:        h.toProtoOS(param.Platform),
		DidType:   h.toProtoDidType(param.DidType),
		Did:       h.buildRequestDid(param.DidType, param.Did),
		Token:     rtaInfo.Token,
		ZoneId:    strconv.FormatInt(param.RequestZone, 10),
		Gender:    zhrtapb.Gender(param.Gender),
		Age:       param.Age,
		Ip:        param.Ip,
		Lat:       param.Lat,
		Lon:       param.Lon,
		Bids:      h.buildBids(rtaAdvs),
	}
}

func (h *Handler) buildBids(rtaAdvs *contract.RtaInfoAdvertisers) []*zhrtapb.Bid {
	out := make([]*zhrtapb.Bid, 0, len(rtaAdvs.AdvertisersData))
	for _, adv := range rtaAdvs.AdvertisersData {
		out = append(out, &zhrtapb.Bid{UserId: adv.AdvertiserID})
	}
	return out
}

func (h *Handler) toProtoOS(platform int) zhrtapb.OSType {
	switch platform {
	case contract.PlatformTypeIOS:
		return zhrtapb.OSType_IOS
	case contract.PlatformTypeAndroid:
		return zhrtapb.OSType_ANDROID
	case contract.PlatformTypeMacosx:
		return zhrtapb.OSType_MACOSX
	case contract.PlatformTypeWindows:
		return zhrtapb.OSType_WINDOWS
	default:
		return zhrtapb.OSType_UNKNOWN_OSType
	}
}

func (h *Handler) toProtoDidType(dt contract.DidType) zhrtapb.DidType {
	switch dt {
	case contract.DidTypeIDFA:
		return zhrtapb.DidType_IDFA
	case contract.DidTypeIMEI:
		return zhrtapb.DidType_IMEI
	case contract.DidTypeOAID:
		return zhrtapb.DidType_OAID
	case contract.DidTypeAndroidID:
		return zhrtapb.DidType_ANDROIDID
	case contract.DidTypeCAID:
		return zhrtapb.DidType_CAID
	default:
		return zhrtapb.DidType_DEFAULT_DidType
	}
}

func (h *Handler) buildRequestDid(deviceType contract.DidType, deviceID string) string {
	if deviceID == "" {
		return ""
	}
	switch deviceType {
	case contract.DidTypeIDFA:
		return crypto.MD5([]byte(strings.ToUpper(deviceID)))
	case contract.DidTypeIMEI, contract.DidTypeAndroidID:
		return crypto.MD5([]byte(strings.ToLower(deviceID)))
	default:
		return crypto.MD5([]byte(deviceID))
	}
}

func (h *Handler) ParseItemIsBidding(rtaResp any, rtaAdvs *contract.RtaInfoAdvertisers) map[*model.FrameItem]bool {
	cr, ok := rtaResp.(*CallResult)
	if !ok {
		return nil
	}

	m := make(map[*model.FrameItem]bool, 64)
	if cr.HTTPErr != nil || cr.Request == nil {
		h.setAllItems(rtaAdvs, m, false)
		return m
	}

	resp := cr.HTTPResp
	if resp == nil || !responseMatchesRequest(cr.Request, resp) {
		h.setAllItems(rtaAdvs, m, false)
		return m
	}

	switch resp.GetCode() {
	case responseCodeNone:
		h.setAllItems(rtaAdvs, m, false)
	case responseCodeAll:
		h.setAllItems(rtaAdvs, m, true)
	case responseCodePart:
		h.setPartItems(rtaAdvs, m, resp.GetResult())
	default:
		h.setAllItems(rtaAdvs, m, false)
	}
	return m
}

func responseMatchesRequest(req *zhrtapb.Request, resp *zhrtapb.Response) bool {
	return resp.GetRequestId() == req.GetRequestId() && resp.GetToken() == req.GetToken()
}

func (h *Handler) setAllItems(rtaAdvs *contract.RtaInfoAdvertisers, m map[*model.FrameItem]bool, v bool) {
	for _, adv := range rtaAdvs.AdvertisersData {
		for _, it := range adv.Items {
			m[it] = v
		}
	}
}

func (h *Handler) setPartItems(rtaAdvs *contract.RtaInfoAdvertisers, m map[*model.FrameItem]bool, results []*zhrtapb.RTAResult) {
	if len(results) == 0 {
		return
	}
	rtaUserIDs := make([]int64, 0, len(results))
	for _, result := range results {
		rtaUserIDs = append(rtaUserIDs, result.UserId)
	}
	for _, adv := range rtaAdvs.AdvertisersData {
		if slice.Contain(rtaUserIDs, adv.AdvertiserID) {
			for _, it := range adv.Items {
				m[it] = true
			}
		}
	}
}

func (h *Handler) statsdErr(err error, httpStatus int) {
	incrementHTTPErr(h.errCode(err, httpStatus))
}

func (h *Handler) errCode(err error, httpStatus int) int {
	switch {
	case errors.Is(err, TimeoutStatusCodeErr):
		return 1
	case errors.Is(err, InvalidStatusCodeErr):
		return 2
	case err != nil:
		return 3
	case httpStatus != 0 && httpStatus != 200:
		return 4
	default:
		return 0
	}
}
