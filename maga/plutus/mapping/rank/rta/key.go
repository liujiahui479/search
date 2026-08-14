package rta

import "time"

const (
	defaultFieldCount = 32

	RTARedisKeyPrefix = "rta:"

	redisKeyTTL = time.Hour
)

const (
	rtaRequestBucket  = "plutus-adserver-service.rta.req.%s.count"
	rtaResponseBucket = "plutus-adserver-service.rta.res.%s.result.%d.count"
	rtaTimeBucket     = "plutus-adserver-service.rta.token.%s.time"
)
