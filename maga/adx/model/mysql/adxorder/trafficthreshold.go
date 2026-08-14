package adxorder

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type TrafficThreshold struct {
	MinRate    int64
	Thresholds []*ThresholdData
}

type ThresholdData struct {
	FillRate  int64
	Threshold int64
}

func NewTrafficThreshold(minRate int64) *TrafficThreshold {
	return &TrafficThreshold{
		MinRate:    minRate,
		Thresholds: []*ThresholdData{},
	}
}

func (t *TrafficThreshold) ParseString(ctx context.Context, str string) *TrafficThreshold {
	if str == "" {
		return nil
	}
	trafficData := strings.Split(str, ",")
	if len(trafficData) < leastTrafficDataLen {
		log.Errorf(ctx, "rtb order parse traffic_ctrl format err: %s", str)
		return nil
	}
	minRate, err := strconv.ParseInt(strings.Trim(trafficData[0], " "), 10, 64)
	if err != nil {
		log.Errorf(ctx, "rtb order parse traffic_ctrl min format err: %s", str)
		return nil
	}
	tmpTraffic := NewTrafficThreshold(minRate)

	for _, val := range trafficData[1:] {
		ctrlData := strings.Split(val, ":")
		if len(ctrlData) != 2 {
			log.Errorf(ctx, "rtb order parse traffic_ctrl ctrl format err: %s", str)
			return nil
		}
		ctrlThres, err := strconv.ParseInt(ctrlData[0], 10, 64)
		if err != nil {
			log.Errorf(ctx, "rtb order parse traffic_ctrl ctrl threshold format str: %s, err: %s", str, err)
			return nil
		}
		trafThres, err := strconv.ParseInt(ctrlData[1], 10, 64)
		if err != nil {
			log.Errorf(ctx, "rtb order parse traffic_ctrl ctrl traffic format str: %s, err: %s", str, err)
			return nil
		}
		tmpTraffic.Thresholds = append(tmpTraffic.Thresholds, &ThresholdData{ctrlThres, trafThres})
	}
	return tmpTraffic
}
