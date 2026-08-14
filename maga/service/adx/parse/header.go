package parse

import (
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	HeaderXAD = "X-AD"
	Headerxad = "x-ad"
	HeaderXAd = "X-Ad"
)

func ProcessHeaderXAD(headers map[string]string) map[string]string {
	if len(headers) == 0 {
		return headers
	}
	var xad string
	for _, key := range []string{HeaderXAd, Headerxad, HeaderXAD} {
		if v, ok := headers[key]; ok {
			xad = v
		}
	}
	for _, part := range strings.Split(xad, ";") {
		if len(strings.Trim(part, " ")) == 0 {
			continue
		}
		values := strings.Split(part, ":")
		if len(values) != 2 {
			continue
		}

		tt := strings.Split(values[1], ",")
		for _, t := range tt {
			ttt := strings.Split(t, "=")
			if len(ttt) != 2 {
				key := fmt.Sprintf("x-ad.%s", values[0])
				headers[key] = t
			} else {
				key := fmt.Sprintf("x-ad.%s.%s", values[0], ttt[0])
				headers[key] = ttt[1]
			}
		}
	}
	return headers
}

func ProcessHeaderAdParam(request *assigner_thrift.Request) (pageOffset, pageLimit int64) {

	param := map[string]interface{}{}
	err := json.Unmarshal(byteconv.StringToBytes(request.Info["X-Ad-Params"]), &param)
	if err != nil {
		return 0, 0
	}
	pageOffsetIface, ok := param["page-offset"]
	if ok {
		switch pageOffsetIface.(type) {
		case float64:
			pageOffset = int64(pageOffsetIface.(float64))
		case string:
			pageOffset, err = strconv.ParseInt(pageOffsetIface.(string), 10, 64)
			if err != nil {
				return 0, 0
			}
		default:
			return 0, 0
		}
	} else {
		pageOffset = 0
	}

	pageLimitIface, ok := param["page-limit"]
	if ok {
		switch pageLimitIface.(type) {
		case float64:
			pageLimit = int64(pageLimitIface.(float64))
		case string:
			pageLimit, err = strconv.ParseInt(pageLimitIface.(string), 10, 64)
			if err != nil {
				return 0, 0
			}
		default:
			return 0, 0
		}
	} else {
		pageLimit = 0
	}
	return pageOffset, pageLimit
}
