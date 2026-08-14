package recalldeliverdb

import "sync"

type RecallDeliverCache struct {
	data sync.Map
}

func NewRecallDeliverCache() *RecallDeliverCache {
	return &RecallDeliverCache{}
}

func (c *RecallDeliverCache) Get(creativeID int64) *RecallDeliverData {
	v, ok := c.data.Load(creativeID)
	if !ok || v == nil {
		return defaultData(creativeID)
	}
	if val, ok := v.(*RecallDeliverData); ok {
		return val
	}
	return defaultData(creativeID)
}

func (c *RecallDeliverCache) Set(creativeID int64, d *RecallDeliverData) {
	c.data.Store(creativeID, d)
}
