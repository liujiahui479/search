package option

import (
	"fmt"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/zae"
	"github.com/go-redis/redis/v8"
)

type Redis struct {
	App string `yaml:"app" validate:"required"`

	Name string `yaml:"name" validate:"required"`

	ReadTimeout  time.Duration `yaml:"readTimeout"`
	WriteTimeout time.Duration `yaml:"writeTimeout"`

	Channels []string `yaml:"channels"`
}

func NewRedisCmdable(opt Redis) (redis.Cmdable, error) {
	gobaseOpt := &baseredis.Options{
		ReadTimeout:  opt.ReadTimeout,
		WriteTimeout: opt.WriteTimeout,
		MaxRetries:   1,
	}
	pool, err := baseredis.DiscoveryDependentWithOptions(opt.App, opt.Name, gobaseOpt)
	if err != nil {
		return nil, fmt.Errorf("discover redis: %w", err)
	}
	return baseredis.NewRWClient(pool), nil
}

func NewRedisClient(app, name string) (*redis.Client, error) {
	addr, err := zae.DiscoveryDependentOne(zae.ResourceRWRedis, app, name, "primary")
	if err != nil {
		return nil, fmt.Errorf("discover redis: %w", err)
	}

	password, _ := addr.User.Password()
	return redis.NewClient(&redis.Options{
		Addr:     addr.Host,
		Username: addr.User.Username(),
		Password: password,
	}), nil
}
