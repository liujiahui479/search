package sdk

import (
	"context"
	"encoding/base64"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/xor"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (f *FillThirdSDK) setEncrytData(ctx context.Context, logmap map[string]string) {
	var edStr string
	first := true
	for _, key := range f.trackEncryptKeys {
		value := logmap[key]
		if value == "" {
			continue
		}
		if !first {
			edStr += "&"
		}
		edStr += key
		edStr += "="
		edStr += value
		first = false
		logmap[key] = ""
	}
	var enCed string
	if res, err := xor.XorEncrypt([]byte(edStr)); err == nil {
		enCed = base64.URLEncoding.EncodeToString(res)
	} else {
		log.Errorf(ctx, "track encrypt %s fail:%v", edStr, err)
	}
	logmap["ed"] = enCed
}

func (f *FillThirdSDK) constructTracks(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, dspInfo *adxdsp.AdxDsp, positionID string) []string {
	modelCtx := requestCtx.GetBizContext()
	device := user.GetBizUser().DeviceInfo
	logs := map[string]string{
		"at":        "__ACTION_TYPE__",
		"co":        "__COST__",
		"bp":        "__COST__",
		"bs":        "__BID_STATUS__",
		"tsi":       "__THIRD_SESSION_ID__",
		"wp":        "__WIN_PRICE__",
		"it":        "__FILTER_REASON__",
		"as":        "3",
		"cv":        requestCtx.GetBizContext().ClientVersion,
		"ts":        cast.ToString(requestCtx.GetBizContext().Timestamp.Unix()),
		"si":        requestCtx.GetCommonContext().RequestId(),
		"lu":        cast.ToString(user.MemberId()),
		"az":        cast.ToString(requestCtx.GetBizContext().ZoneID),
		"ut":        user.GetBizUser().UserTrackID,
		"pf":        user.GetBizUser().DeviceInfo.OS,
		"za":        base64.URLEncoding.EncodeToString(byteconv.StringToBytes(requestCtx.GetBizContext().AppZa)),
		"dspi":      cast.ToString(dspInfo.ID),
		"nt":        modelContext.GetNetworkStr(device.Network),
		"dn":        dspInfo.Name,
		"tpid":      positionID,
		"cc":        strconv.FormatInt(modelCtx.CityCode, 10),
		"et":        f.getStartType(modelCtx.StartType),
		"androidid": device.AndroidID,
		"clicd":     device.VersionCode,
		"di":        positionID,
		"atp":       cast.ToString(requestCtx.GetBizContext().AppType),
	}
	if requestCtx.GetBizContext().Headers["content_id"] != "" {
		logs["ctid"] = requestCtx.GetBizContext().Headers["content_id"]
	}
	if requestCtx.GetBizContext().Headers["content_type"] != "" {
		logs["ctp"] = requestCtx.GetBizContext().Headers["content_type"]
	}
	if requestCtx.GetBizContext().Headers["content_token"] != "" {
		logs["ctk"] = requestCtx.GetBizContext().Headers["content_token"]
	}

	if user.GetBizUser().VIPType != nil {
		logs["vt"] = strconv.FormatInt(int64(typeconv.ToValue(user.GetBizUser().VIPType)), 10)
	} else {
		logs["vt"] = "0"
	}

	if modelCtx.PlatformType == modelContext.PlatformTypeIOS {
		logs["idfaimei"] = device.IDFA
	} else if modelCtx.PlatformType == modelContext.PlatformTypeAndroid {
		logs["idfaimei"] = device.IMEI
		logs["oaid"] = device.OAID
		logs["oaidh"] = modelCtx.Headers["OAID_H"]
	}
	f.setEncrytData(ctx, logs)
	first := true
	logURl := "https://sugar.zhihu.com/ad-track/adx_log?"
	for key, value := range logs {
		if value == "" {
			continue
		}
		if first {
			logURl += key + "=" + url.QueryEscape(value)
			first = false
		} else {
			logURl += "&" + key + "=" + url.QueryEscape(value)
		}
	}
	return []string{logURl}
}

func (f *FillThirdSDK) getStartType(startType modelContext.StartType) string {
	if startType == "" {
		return ""
	}
	switch startType {
	case modelContext.StartTypeCold:
		return "cold_start"
	case modelContext.StartTypeWarm:
		return "warm_start"
	}
	return ""
}
