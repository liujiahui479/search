package memberiddb

import (
	"context"
	"errors"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type MemberIDKV struct {
	Rdb redis.Client `inject:"redis"`

	Key string `inject:"redisKey"`

	data map[int64]struct{}
}

func NewRedisKV(rdb redis.Client, key string) (*MemberIDKV, error) {
	storage := &MemberIDKV{
		Rdb: rdb,
		Key: key,
	}

	if err := storage.load(); err != nil {
		return nil, err
	}

	go func() {
		for {
			time.Sleep(3 * time.Minute) //nolint:mnd // 3 分钟
			if err := storage.load(); err != nil {
				log.Errorf(context.Background(), "[BlackUsersCacheSyncErr] err: %+v", err)
			}

		}
	}()

	return storage, nil
}

func (s *MemberIDKV) InitKV(config map[string]string) (any, error) {
	if err := s.load(); err != nil {
		return nil, err
	}

	go func() {
		for {
			time.Sleep(3 * time.Minute) //nolint:mnd // 3 分钟
			if err := s.load(); err != nil {
				log.Errorf(context.Background(), "[BlackUsersCacheSyncErr] err: %+v", err)
			}

		}
	}()
	return s, nil
}

func (s *MemberIDKV) load() error {
	ctx := context.Background()
	result, err := s.Rdb.SMembers(ctx, s.Key).Result()
	if errors.Is(err, redis.Nil) {
		s.data = make(map[int64]struct{})
		return nil
	}
	if err != nil {
		return err
	}

	data := make(map[int64]struct{}, len(result))
	for _, str := range result {
		id, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			continue
		}

		data[id] = struct{}{}
	}

	s.data = data

	return nil
}

func (s *MemberIDKV) Get(ctx context.Context, memberID int64) (struct{}, error) {
	_, ok := s.data[memberID]
	if !ok {
		return struct{}{}, db.ErrNotFound
	}
	return struct{}{}, nil
}

func (s *MemberIDKV) Set(ctx context.Context, memberID int64, _ struct{}) error {
	return nil
}

func (s *MemberIDKV) Del(ctx context.Context, memberID int64) error {
	return nil
}
