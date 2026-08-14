package userpackdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/zae"
)

type RedisKV struct {
	RDB      redis.Client `inject:"redis"`
	userList []int64
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	userList, err := r.load()
	if err != nil && zae.IsProdEnv() {
		return nil, fmt.Errorf("new user pack db: %w", err)
	}
	if len(userList) == 0 && zae.IsProdEnv() {
		return nil, errors.New("new user pack db: user list is empty")
	}
	r.userList = userList
	go r.asyncLoad()
	return r, nil
}

func (r *RedisKV) Get(_ context.Context, userID int64) (bool, error) {
	for _, uid := range r.userList {
		if uid == userID {
			return true, nil
		}
	}
	return false, nil
}

func (r *RedisKV) asyncLoad() {
	for {
		time.Sleep(time.Hour * 1)
		userList, err := r.load()
		if err != nil {
			log.Errorf(context.Background(), "user pack HGet error %s", err)
			continue
		}
		r.userList = userList
	}
}

func (r *RedisKV) load() ([]int64, error) {
	result := r.RDB.Get(context.Background(), "ad-adx:c4_c5_creator")
	if errors.Is(result.Err(), redis.Nil) {
		return nil, nil
	}
	if result.Err() != nil {
		return nil, result.Err()
	}
	userIDStrs := strings.Split(result.String(), ",")
	userIDs := make([]int64, 0, len(userIDStrs))
	for _, userIDStr := range userIDStrs {
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			log.Errorf(context.Background(), "user pack strconv.ParseInt error %s", err)
			continue
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, nil
}

func (r *RedisKV) Set(_ context.Context, _ int64, val bool) error {
	return nil
}

func (r *RedisKV) Del(_ context.Context, _ int64) error {
	return nil
}
