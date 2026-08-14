package jdrta

import (
	"sort"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

func sign(secretKey string, reqMap map[string]string) string {
	keys := make([]string, 0, len(reqMap))
	for key := range reqMap {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	values := make([]string, 0, len(reqMap))
	var value string
	for _, key := range keys {
		value = reqMap[key]
		if value != "" {
			values = append(values, value)
		}
	}

	return crypto.HMACSHA256(secretKey, strings.Join(values, "&"))
}

func constructHeader(secretKey string, reqMap map[string]string) map[string]string {
	return map[string]string{
		JDHeaderContentType: JDHeaderContentTypeValue,
		JDHeaderSignature:   sign(secretKey, reqMap),
	}
}

func constructDeviceIDType(deviceIDType int64) string {
	switch deviceIDType {
	case model.DeviceIDTypeIMEI:
		return "0"
	case model.DeviceIDTypeIDFA:
		return "1"
	case model.DeviceIDTypeOAID:
		return "2"
	default:
		return "3"
	}
}

func constructDeviceID(deviceIDType int64, deviceID string) string {
	if deviceID == "" {
		return ""
	}
	switch deviceIDType {
	case model.DeviceIDTypeIMEI:
		return strings.ToLower(crypto.MD5([]byte(strings.ToLower(deviceID))))
	case model.DeviceIDTypeIDFA:
		return strings.ToUpper(crypto.MD5([]byte(strings.ToUpper(deviceID))))
	case model.DeviceIDTypeOAID:
		return deviceID
	default:
		return strings.ToLower(crypto.MD5([]byte(strings.ToLower(deviceID))))
	}
}

func constructBidStrategys(infos []*JDRTAInfo) (
	strategySkus map[int64]string, strategyBids map[int64]float64, strategyIDs map[int64]struct{},
) {
	strategySkus = make(map[int64]string)
	strategyBids = make(map[int64]float64)
	strategyIDs = make(map[int64]struct{})

	for _, info := range infos {
		var sku string
		if len(info.SkuIDs) > 0 {
			sku = info.SkuIDs[0]
		}
		for _, rtaStr := range info.RTAIDs {
			rtaID, _ := strconv.ParseInt(rtaStr, 10, 64)
			strategyIDs[rtaID] = struct{}{}

			if sku != "" {
				strategySkus[rtaID] = sku
			}

			if info.Bid != 0 {
				strategyBids[rtaID] = info.Bid
			}
		}
	}

	return strategySkus, strategyBids, strategyIDs
}
