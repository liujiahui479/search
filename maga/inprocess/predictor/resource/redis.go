package resource

import (
	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
)

const (
	RedisDriverV8 = "v8"
)

func (r *resource) newRedis(res option.Resource[option.Redis]) (redis.Client, error) {
	switch res.Driver {
	case RedisDriverV8:
		return option.NewRedisCmdable(res.Options)
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}
