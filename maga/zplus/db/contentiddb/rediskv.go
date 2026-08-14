package contentiddb

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/go-redis/redis/v8"
)

const loadContentFail = "%s.kv.content_index.load.fail.count"

type RedisKV struct {
	Rdb redis.Cmdable `inject:"redis"`

	ids     []model.FrameUniqueID
	appName string
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {

	s.appName = os.Getenv("ZAE_APP_NAME")
	if s.appName == "" {
		return nil, fmt.Errorf("env ZAE_APP_NAME is empty")
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, s.Start(context.Background())
}

func NewRedisKV(rdb redis.Cmdable) (*RedisKV, error) {
	store := &RedisKV{Rdb: rdb}

	store.appName = os.Getenv("ZAE_APP_NAME")
	if store.appName == "" {
		return nil, fmt.Errorf("env ZAE_APP_NAME is empty")
	}

	if err := store.load(); err != nil {
		return nil, err
	}

	return store, store.Start(context.Background())
}

func (s *RedisKV) Start(ctx context.Context) error {
	const interval = time.Minute * 2
	go func() {
		for {
			time.Sleep(interval + time.Duration(rand.Intn(int(interval))))
			if err := s.load(); err != nil { //nolint:contextcheck // 每次加载使用独立的 context
				log.Errorf(ctx, "load content id failed: %v", err)
				statsd.Increment(fmt.Sprintf(loadContentFail, s.appName))
				continue
			}
		}
	}()
	return nil
}

func (s *RedisKV) load() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	ids, err := s.get(ctx)
	if err != nil {
		return err
	}

	s.ids = ids

	return nil
}

func (s *RedisKV) Get(ctx context.Context, _ struct{}) ([]model.FrameUniqueID, error) {
	return s.ids, nil
}

const scanCount = 1 << 12

func (s *RedisKV) get(ctx context.Context) ([]model.FrameUniqueID, error) {
	var cursor uint64
	ids := make([]model.FrameUniqueID, 0, scanCount)

	for {
		result, newCursor, err := s.Rdb.SScan(ctx, "index:inverted:processing:content", cursor, "", scanCount).Result()
		if err != nil {
			return nil, err
		}
		for _, id := range result {
			if len(id) == 0 {
				log.Warnf(ctx, "empty id found")
				continue
			}
			uniqueID, err := parseID(id)
			if err != nil {
				return nil, err
			}
			ids = append(ids, uniqueID)
		}

		if newCursor == 0 {
			break
		}

		cursor = newCursor
	}

	return ids, nil
}

func parseID(str string) (model.FrameUniqueID, error) {
	split := strings.Split(str, ":")
	//nolint:mnd // id format: ${content_type}:${content_id}

	if len(split) != 2 {
		return model.FrameUniqueID{}, fmt.Errorf("invalid id len: [%v]", str)
	}

	docType, err := parseContentType(split[0])
	if err != nil {
		return model.FrameUniqueID{}, err
	}

	id, err := strconv.ParseInt(split[1], 10, 64)
	if err != nil {
		return model.FrameUniqueID{}, fmt.Errorf("invalid id: [%v]", id)
	}

	return model.FrameUniqueID{Id: id, DocType: docType}, nil
}

func parseContentType(typ string) (content.DocType_Type, error) {
	switch typ {
	case "answer":
		return content.DocType_Answer, nil
	case "post":
		return content.DocType_Article, nil
	case "zvideo":
		return content.DocType_ZVideo, nil
	case "pin":
		return content.DocType_Pin, nil
	}
	return content.DocType_Unknown, fmt.Errorf("unknow content type: %s", typ)
}

func (s *RedisKV) Set(ctx context.Context, k struct{}, _ []model.FrameUniqueID) error { return nil }

func (s *RedisKV) Del(context.Context, struct{}) error { return nil }
