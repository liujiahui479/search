package topicdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	redisKeyFormat     = "ad-effect:product_list:%s"
	productTopicFormat = "ad-effect:product:topic:%d"
	sscanOffset        = 10
	oneDayTime         = time.Hour * 24
)

type Key struct {
	Date   string
	ZoneID int64
}

type RedisKV struct {
	Redis redis.Client `inject:"Redis"`

	productTopics map[int64]map[int64]struct{}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	ctx := context.Background()
	err := r.load(ctx)
	if err != nil {
		return nil, err
	}

	go r.syncLoad(ctx)
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, productID int64) (map[int64]struct{}, error) {
	if r.productTopics == nil {
		return nil, errors.New("no product topics")
	}
	return r.productTopics[productID], nil
}

func (r *RedisKV) Set(ctx context.Context, k int64, v map[int64]struct{}) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k int64) error {
	panic("implement me")
}

func (r *RedisKV) syncLoad(ctx context.Context) {
	for {
		time.Sleep(time.Hour * 1)
		if err := r.load(ctx); err != nil {
			log.Errorf(ctx, "sync load product topics error %s", err)
		}
	}
}

func (r *RedisKV) load(ctx context.Context) error {
	result, err := r.rdbWithTime(ctx, time.Now())
	if err != nil {
		return err
	}

	if len(result) == 0 {
		result, err = r.rdbWithTime(ctx, time.Now().Add(-oneDayTime))
		if err != nil {
			return err
		}
	}

	productTopics := make(map[int64]map[int64]struct{}, len(result))
	for _, productID := range result {
		topicKey := fmt.Sprintf(productTopicFormat, productID)
		topicResult, err := r.Redis.Get(ctx, topicKey).Result()
		if err != nil {
			log.Errorf(ctx, "topic get key error %s key:%s", err, topicKey)
			continue
		}

		topicResults := strings.Split(topicResult, ",")
		if len(topicResults) == 0 {
			log.Errorf(ctx, "topic strings.Split is empty %s", topicResults)
			continue
		}
		topics := make(map[int64]struct{}, len(topicResult))
		for _, topicID := range topicResults {
			topic, err := strconv.ParseInt(topicID, 10, 64)
			if err != nil {
				log.Errorf(ctx, "topic strconv.ParseInt error %s topic:%s", err, topicID)
				continue
			}
			topics[topic] = struct{}{}
		}
		productTopics[productID] = topics
	}
	r.productTopics = productTopics
	return nil
}

func (r *RedisKV) rdbWithTime(ctx context.Context, t time.Time) ([]int64, error) {
	productKey := fmt.Sprintf(redisKeyFormat, t.Format("20060102"))
	result, err := r.rdbSScan(ctx, productKey)
	if err != nil {
		return nil, fmt.Errorf("topic sscan error %w key: %s", err, productKey)
	}
	return result, nil
}

func (r *RedisKV) rdbSScan(ctx context.Context, redisKey string) ([]int64, error) {
	var cursor uint64
	products := make([]int64, 0, 1<<sscanOffset)
	for {
		result, cur, err := r.Redis.SScan(ctx, redisKey, cursor, "", 1<<sscanOffset).Result()
		if err != nil {
			return products, err
		}

		cursor = cur
		for _, productID := range result {
			product, err := strconv.ParseInt(productID, 10, 64)
			if err != nil {
				log.Errorf(ctx, "product strconv.ParseInt error %s topic:%s", err, productID)
				continue
			}
			products = append(products, product)
		}

		if cursor == 0 {
			break
		}
	}
	return products, nil
}
