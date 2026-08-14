package zhihu

import (
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	statsdZhRtaHTTPCode = "rta.zh.http.code_%d.count"
	statsdZhRtaHTTPErr  = "rta.zh.http.err_%d.count"
	statsdZhRtaToken    = "rta.zh.token.%s.action.%v.count"
)

func warpStatsd(metric string) string {
	return fmt.Sprintf("%s.%s", zae.Service(), metric)
}

func incrementHTTPCode(code int) {
	statsd.Increment(warpStatsd(fmt.Sprintf(statsdZhRtaHTTPCode, code)))
}

func incrementHTTPErr(code int) {
	statsd.Increment(warpStatsd(fmt.Sprintf(statsdZhRtaHTTPErr, code)))
}

func incrementTokenMetric(token, action string) {
	statsd.Increment(warpStatsd(fmt.Sprintf(statsdZhRtaToken, token, action)))
}
