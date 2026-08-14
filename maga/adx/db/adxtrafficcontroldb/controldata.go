package adxtrafficcontroldb

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
)

type controlData struct {
	reqNum     int64
	deliverNum int64
	ratio      int64
	threshold  *adxorder.TrafficThreshold
	resetTS    int64
	createTS   int64
}

func newControlData() *controlData {
	now := time.Now().Unix()
	return &controlData{
		resetTS:  now,
		createTS: now,
	}
}

func (c *controlData) reset() {
	c.resetTS = time.Now().Unix()

	if c.reqNum < leastReqNum {
		return
	}

	r := c.reqNum / leastReqNum

	c.reqNum = leastReqNum
	c.deliverNum /= r
}

func (c *controlData) GetRatio() int64 {
	return c.ratio
}
