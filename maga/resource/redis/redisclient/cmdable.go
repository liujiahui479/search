package redisclient

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/redis"
)

type Redis struct{}

func (r *Redis) GenerateResource(name string, config map[string]string) (any, error) {
	return redis.NewCmdRedisClient(name, config)
}
