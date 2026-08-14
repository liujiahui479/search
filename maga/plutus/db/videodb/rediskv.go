package videodb

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type RedisKV struct {
	Rdb     redis.Client                                     `inject:"redis"`
	VideoKV db.BatchKV[int64, *video_board_thrift.VideoMeta] `inject:"videoKV"`
	Cache   cache.Cache                                      `inject:"cache"`
	expire  time.Duration
}

func (s *RedisKV) InitKV(_ map[string]string) (any, error) {
	s.expire = time.Minute * 10
	if s.Cache.Capacity > 0 {
		return cache.NewBatchCache[int64, *video_board_thrift.VideoMeta](s.Cache, s)
	}
	return s, nil
}

func (s *RedisKV) removeDuplicateInt64(videoIDs []int64) []int64 {
	allKeys := make(map[int64]bool, len(videoIDs))
	result := make([]int64, 0, len(videoIDs))
	for _, videoID := range videoIDs {
		if _, value := allKeys[videoID]; !value {
			allKeys[videoID] = true
			result = append(result, videoID)
		}
	}
	return result
}

func (s *RedisKV) Get(ctx context.Context, videoIDs []int64) (map[int64]*video_board_thrift.VideoMeta, error) {
	if len(videoIDs) == 0 {
		return nil, nil
	}
	videoIDs = s.removeDuplicateInt64(videoIDs)
	redisKeys := s.genRedisKeys(videoIDs)
	result := make(map[int64]*video_board_thrift.VideoMeta, len(videoIDs))
	resp, err := s.Rdb.MGet(ctx, redisKeys...).Result()
	if err != nil {
		return nil, err
	}
	misses := make([]int64, 0, len(videoIDs))

	for i, data := range resp {
		if data == nil {
			misses = append(misses, videoIDs[i])
			continue
		}

		videoMeta := &video_board_thrift.VideoMeta{}
		videoMetaStr := data.(string)
		err = json.Unmarshal([]byte(videoMetaStr), videoMeta)
		if err != nil {
			log.Errorf(ctx, "video board redis get unmarshal error: %v videoID:%d val:%s", err, videoIDs[i], videoMetaStr)
			continue
		}
		result[videoIDs[i]] = videoMeta
	}

	if len(misses) == 0 {
		return result, nil
	}

	sourceResult, _ := s.VideoKV.Get(ctx, misses)
	for videoID, videoMeta := range sourceResult {
		result[videoID] = videoMeta
	}
	go func() {
		backgroundCtx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		err := s.Set(backgroundCtx, sourceResult)
		if err != nil {
			log.Errorf(ctx, "video board redis set error: %v", err)
		}
	}()
	return result, nil
}

func (s *RedisKV) genRedisKeys(videoIDs []int64) []string {
	redisKeys := make([]string, 0, len(videoIDs))
	for _, videoID := range videoIDs {
		redisKeys = append(redisKeys, fmt.Sprintf("video_board:%d", videoID))
	}
	return redisKeys
}

func (s *RedisKV) Set(ctx context.Context, videoData map[int64]*video_board_thrift.VideoMeta) (errs error) {
	if len(videoData) == 0 {
		return nil
	}
	_, err := s.Rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for videoID, videoMeta := range videoData {
			if videoID == 0 || videoMeta == nil {
				continue
			}
			videoMetaByte, err := json.Marshal(videoMeta)
			if err != nil {
				log.Errorf(ctx, "video board redis set marshal error: %v", err)
				continue
			}
			pipe.Set(ctx, fmt.Sprintf("video_board:%d", videoID), string(videoMetaByte), s.expire)
		}
		return nil
	})

	return err
}

func (s *RedisKV) Del(_ context.Context, _ []int64) error { return nil }
