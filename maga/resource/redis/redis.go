package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/zae"
	"github.com/go-redis/redis/v8"
)

type LogDiscord struct{}

func (receiver LogDiscord) Printf(ctx context.Context, format string, v ...interface{}) {
}

func getTimeout(config map[string]string) (time.Duration, time.Duration) {
	var readTimeout, writeTimeout time.Duration
	if v, ok := config["read_timeout"]; ok {
		readTimeout, _ = time.ParseDuration(v)
	}
	if v, ok := config["write_timeout"]; ok {
		writeTimeout, _ = time.ParseDuration(v)
	}
	return readTimeout, writeTimeout
}

func getAppAndName(config map[string]string) (string, string, error) {
	discoveryAPP, ok := config["discovery_app"]
	if !ok {
		return "", "", fmt.Errorf("redis app Name is required, %v", config)
	}

	discoveryName, ok := config["discovery_name"]
	if !ok {
		return "", "", fmt.Errorf("redis name is required, %v", config)
	}
	return discoveryAPP, discoveryName, nil
}

func getChannels(config map[string]string) ([]string, error) {
	channel, ok := config["channels"]
	if !ok {
		return nil, fmt.Errorf("redis channels name is required, %v", config)
	}

	var channels []string
	if err := json.Unmarshal([]byte(channel), &channels); err != nil {
		return nil, fmt.Errorf("redis channels %s unmarshal failed: %v", channel, err)
	}
	return channels, nil
}

func getPoolSize(config map[string]string) (int, error) {
	value := config["pool_size"]
	if value == "" {
		return 0, nil
	}
	poolSize, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("redis pool_size %q parse failed: %w", value, err)
	}
	return poolSize, nil
}

func getOptions(config map[string]string) (*baseredis.Options, error) {
	readTimeout, writeTimeout := getTimeout(config)
	poolSize, err := getPoolSize(config)
	if err != nil {
		return nil, err
	}
	return &baseredis.Options{
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		PoolSize:     poolSize,
	}, nil
}

func NewCmdRedisClient(name string, config map[string]string) (redis.Cmdable, error) {
	discoveryAPP, discoveryName, err := getAppAndName(config)
	if err != nil {
		return nil, err
	}

	gobaseOpt, err := getOptions(config)
	if err != nil {
		return nil, err
	}
	pool, err := baseredis.DiscoveryDependentWithOptions(discoveryAPP, discoveryName, gobaseOpt)
	if err != nil {
		return nil, fmt.Errorf("redis:%v discover redis: %w", name, err)
	}
	return baseredis.NewRWClient(pool), nil
}

func NewPubSubRedisClient(name string, config map[string]string) (*redis.PubSub, error) {
	discoveryAPP, discoveryName, err := getAppAndName(config)
	if err != nil {
		return nil, err
	}

	addr, err := zae.DiscoveryDependentOne(zae.ResourceRWRedis, discoveryAPP, discoveryName, "primary")
	if err != nil {
		return nil, fmt.Errorf("discover pubsub redis: %w", err)
	}

	channels, err := getChannels(config)
	if err != nil {
		return nil, err
	}

	password, _ := addr.User.Password()
	readTimeout, writeTimeout := getTimeout(config)
	return redis.NewClient(&redis.Options{
		Addr:         addr.Host,
		Username:     addr.User.Username(),
		Password:     password,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}).Subscribe(context.Background(), channels...), nil
}
