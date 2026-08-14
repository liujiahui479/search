package rta

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/rtadb"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const didFrequencyKeyPrefix = "rta:frequency:"

type Frequency struct {
	redis redis.Client
}

func NewFrequency(rdb redis.Client) *Frequency {
	return &Frequency{redis: rdb}
}

func (f *Frequency) key(did string) string {
	return didFrequencyKeyPrefix + did
}

func (f *Frequency) GetFrequencyByDid(ctx context.Context, did string) map[string]map[string]int64 {
	if f == nil || f.redis == nil || did == "" {
		return nil
	}
	resp, err := f.redis.Get(ctx, f.key(did)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "[GetFrequencyByDidErr] key: %s, err: %+v", f.key(did), err)
		return nil
	}
	data := make(map[string]map[string]int64)
	if resp == "" {
		return data
	}
	if err = json.Unmarshal([]byte(resp), &data); err != nil {
		log.Errorf(ctx, "[GetFrequencyByDidErr] json unmarshal err: %+v", err)
		return nil
	}
	return data
}

func (f *Frequency) CheckFrequency(freqData map[string]map[string]int64, currentTime time.Time, rtaInfo *rtadb.RTAInfo) bool {
	if rtaInfo == nil || rtaInfo.Frequency <= 0 {
		return true
	}
	hour := currentTime.Format("2006010215")
	if freqData == nil {
		return true
	}
	tokenFreq := freqData[rtaInfo.Token]
	if tokenFreq == nil {
		return true
	}
	return tokenFreq[hour] < rtaInfo.Frequency
}

func (f *Frequency) SetFrequency(ctx context.Context, did string, freqData map[string]map[string]int64) {
	if f == nil || f.redis == nil || did == "" || len(freqData) == 0 {
		return
	}
	strData, err := json.Marshal(freqData)
	if err != nil || len(strData) == 0 {
		return
	}
	if err = f.redis.SetEX(ctx, f.key(did), string(strData), time.Hour).Err(); err != nil {
		log.Errorf(ctx, "[SetFrequencyErr] set to redis err: %+v", err)
	}
}
