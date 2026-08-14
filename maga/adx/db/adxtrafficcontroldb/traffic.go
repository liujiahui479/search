package adxtrafficcontroldb

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/go/base/telemetry/log"
	gocache "github.com/patrickmn/go-cache"
)

const (
	defaultExpireTime  = 24 * 60 * 60
	defaultCheckPeroid = 30
	defaultCheckWindow = 10 * 60
	leastReqNum        = 1000
)

type ControlParam struct {
	DspName          string
	DspID            int64
	DealID           string
	TrafficThreshold *adxorder.TrafficThreshold
}

type TrafficControl struct {
	cache  *gocache.Cache
	period int64
	window int64
	minNum int64
	mu     sync.Mutex
}

func (t *TrafficControl) InitKV(_ map[string]string) (any, error) {
	t.period = defaultCheckPeroid
	t.window = defaultCheckWindow
	t.minNum = leastReqNum
	t.cache = gocache.New(0, 0)
	go t.dynamicCheck()
	return t, nil
}

func (t *TrafficControl) IncrReq(helper *ControlParam) {
	if helper.TrafficThreshold == nil {
		return
	}
	key := t.genDataKey(helper.DspID, helper.DealID)
	var cdata *controlData
	t.mu.Lock()
	data, ok := t.cache.Get(key)
	if ok {
		cdata, _ = data.(*controlData)
	} else {
		cdata = newControlData()
		cdata.ratio = helper.TrafficThreshold.MinRate
		t.cache.Set(key, cdata, 0)
	}
	cdata.reqNum++
	cdata.threshold = helper.TrafficThreshold
	t.mu.Unlock()
}

func (t *TrafficControl) IncrDeliver(helper *ControlParam) {
	if helper.TrafficThreshold == nil {
		return
	}

	key := t.genDataKey(helper.DspID, helper.DealID)

	var cdata *controlData

	t.mu.Lock()

	data, ok := t.cache.Get(key)

	if ok {
		cdata, _ = data.(*controlData)
	} else {
		cdata = newControlData()
		cdata.ratio = helper.TrafficThreshold.MinRate
		t.cache.Set(key, cdata, 0)
	}

	cdata.deliverNum++
	cdata.threshold = helper.TrafficThreshold

	t.mu.Unlock()
}

func (t *TrafficControl) getData(key string) *controlData {
	if data, ok := t.cache.Get(key); ok {
		return data.(*controlData)
	}
	return nil
}

func (t *TrafficControl) calcRadio() {
	now := time.Now().Unix()

	items := t.cache.Items()

	for key, item := range items {
		cdata, _ := item.Object.(*controlData)
		if now-cdata.createTS > defaultExpireTime {
			log.Warnf(context.Background(), "dynamicCheck, key: %s, data: %v, expired", key, cdata)
			t.cache.Delete(key)
			continue
		}

		if cdata.threshold == nil {
			t.cache.Delete(key)
			continue
		}

		if now-cdata.resetTS > t.window {
			cdata.reset()
		}

		if cdata.reqNum < t.minNum {
			continue
		}

		newRadio := cdata.threshold.MinRate

		fillRate := cdata.deliverNum * 100 / cdata.reqNum

		for _, ths := range cdata.threshold.Thresholds {
			if fillRate < ths.FillRate {
				break
			}
			newRadio = ths.Threshold
		}

		cdata.ratio = newRadio
	}
}

func (t *TrafficControl) dynamicCheck() {
	for {
		time.Sleep(time.Duration(t.period) * time.Second)
		t.calcRadio()
	}
}

func (t *TrafficControl) GetRatio(helper *ControlParam) int64 {
	if helper.TrafficThreshold == nil {
		return 0
	}

	key := t.genDataKey(helper.DspID, helper.DealID)

	data := t.getData(key)

	if data == nil {

		return helper.TrafficThreshold.MinRate
	}

	return data.GetRatio()
}

func (t *TrafficControl) genDataKey(pid int64, tagID string) string {
	return fmt.Sprintf("p%d_d%s", pid, tagID)
}
