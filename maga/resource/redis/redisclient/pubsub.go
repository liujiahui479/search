package redisclient

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/redis"
)

type RedisPubSub struct{}

func (r *RedisPubSub) GenerateResource(name string, config map[string]string) (any, error) {
	return redis.NewPubSubRedisClient(name, config)
}
