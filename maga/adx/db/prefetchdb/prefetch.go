package prefetchdb

import (
	"context"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/go/base/telemetry/log"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
)

type PrefetchKV struct {
	data map[Key][]*creative

	lock sync.RWMutex
}

func (p *PrefetchKV) InitKV(_ map[string]string) (any, error) {
	go func() {
		for {
			p.cleanExpire()
			time.Sleep(defaultCleanPeriod * time.Second)
		}
	}()
	return p, nil
}

func (p *PrefetchKV) Get(_ context.Context, key Key) ([]*adxItem.Creative, error) {
	p.lock.Lock()
	defer p.lock.Unlock()
	ct := p.data[key]
	if len(ct) == 0 {
		return nil, nil
	}
	cts := make([]*adxItem.Creative, 0, len(ct))
	for _, c := range ct {
		cts = append(cts, c.creative)
	}
	return cts, nil
}

func (p *PrefetchKV) Set(_ context.Context, key Key, val []*adxItem.Creative) error {
	if len(val) == 0 {
		return nil
	}
	value := val[0]
	if value.ThirdCreativeID == nil || typeconv.ToValue(value.ThirdCreativeID) == "" {
		return nil
	}
	p.lock.Lock()
	defer p.lock.Unlock()
	creativeCache := &creative{
		timestamp: time.Now().Unix(),
		creative:  value,
	}
	data, ok := p.data[key]
	for _, item := range data {
		if *item.creative.ThirdCreativeID == *value.ThirdCreativeID {
			return nil
		}
	}
	if ok {
		data = append(data, creativeCache)
		p.data[key] = data
	} else {
		p.data[key] = []*creative{creativeCache}
	}
	return nil
}

func (p *PrefetchKV) Del(context.Context, Key) error {
	return nil
}

func (p *PrefetchKV) cleanExpire() {
	p.lock.Lock()
	defer p.lock.Unlock()
	now := time.Now().Unix()
	cache := p.data
	newCache := make(map[Key][]*creative, len(cache))
	ctx := context.Background()
	log.Warnf(ctx, "creativePrefetch cache lens: %d", len(cache))
	for cacheKey, item := range cache {
		if newCache[cacheKey] == nil {
			newCache[cacheKey] = make([]*creative, 0, len(item))
		}
		for _, creativeInfo := range item {
			if now-creativeInfo.timestamp > defaultExpire {
				continue
			}
			newCache[cacheKey] = append(newCache[cacheKey], creativeInfo)
		}
		log.Warnf(ctx, "creativePrefetch cache zoneID:%d dspID:%d val lens: %d", cacheKey.ZoneID, cacheKey.DspID, len(item))
	}
	p.data = newCache
}
