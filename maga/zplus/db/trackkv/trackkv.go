package trackkv

import (
	"context"
	"fmt"
	"time"

	"github.com/chenyanchen/db"
	"github.com/chenyanchen/db/cachekv"
	"github.com/spf13/cast"

	"git.in.zhihu.com/go/base/redis"
)

const (
	zoneAdvertiserKeyFmt = "ad-zp:zone:%s:%d:%d"
	advertiserKeyFmt     = "ad-zplus:advertiser:%s:%d"
	industryKeyFmt       = "ad-zplus:industry:%s:%d"

	lruCapacity = 50000
	cacheTTL    = time.Minute
)

type TrackItem struct {
	ClickClueCnt  int64
	ApiEffClueCnt int64
}

type trackRedis struct {
	rdb redis.Client
}

func (r *trackRedis) Get(ctx context.Context, key string) (*TrackItem, error) {
	vals, err := r.rdb.HMGet(ctx, key, "click_clue_cnt", "clue_cnt").Result()
	if err != nil {
		return nil, err
	}
	if vals[0] == nil && vals[1] == nil {
		return nil, nil
	}
	return &TrackItem{
		ClickClueCnt:  cast.ToInt64(vals[0]),
		ApiEffClueCnt: cast.ToInt64(vals[1]),
	}, nil
}

func (r *trackRedis) Set(_ context.Context, _ string, _ *TrackItem) error { return nil }
func (r *trackRedis) Del(_ context.Context, _ string) error               { return nil }

type TrackTodayKV struct {
	zoneAdvertiserLocalKV db.KV[string, *TrackItem]
	advertiserLocalKV     db.KV[string, *TrackItem]
	industryLocalKV       db.KV[string, *TrackItem]
}

func NewTrackTodayKV(rdb redis.Client) *TrackTodayKV {
	src := &trackRedis{rdb: rdb}
	newLRU := func() db.KV[string, *TrackItem] {
		return cachekv.New[string, *TrackItem](
			cachekv.WithSource[string, *TrackItem](src),
			cachekv.WithSmoothExpires[string, *TrackItem](cacheTTL),
			cachekv.AsLRU[string, *TrackItem](lruCapacity),
		)
	}
	return &TrackTodayKV{
		zoneAdvertiserLocalKV: newLRU(),
		advertiserLocalKV:     newLRU(),
		industryLocalKV:       newLRU(),
	}
}

func (k *TrackTodayKV) GetZoneAdvertiserTrack(ctx context.Context, date string, zoneID, advertiserID int64) (*TrackItem, error) {
	return k.zoneAdvertiserLocalKV.Get(ctx, fmt.Sprintf(zoneAdvertiserKeyFmt, date, zoneID, advertiserID))
}

func (k *TrackTodayKV) GetAdvertiserTrack(ctx context.Context, date string, advertiserID int64) (*TrackItem, error) {
	return k.advertiserLocalKV.Get(ctx, fmt.Sprintf(advertiserKeyFmt, date, advertiserID))
}

func (k *TrackTodayKV) GetIndustryTrack(ctx context.Context, date string, industryID int64) (*TrackItem, error) {
	return k.industryLocalKV.Get(ctx, fmt.Sprintf(industryKeyFmt, date, industryID))
}
