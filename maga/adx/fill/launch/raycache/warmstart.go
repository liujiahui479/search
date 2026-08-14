package raycache

import (
	"context"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/thrift-go/ad_ray_thrift"
)

const (
	minutes15 int64 = 900
)

type warmLaunchContext struct {
	*ad_ray_thrift.GloryToken
	StartTime  int64
	EndTime    int64
	WarmSecond int64
}

func (r *RayCache) GetWarmStartSecond(timestamp int64) int64 {
	for _, item := range r.WarmStrategy {

		if timestamp >= item.StartTime && timestamp < item.EndTime && item.WarmSecond > 0 {
			return item.WarmSecond
		}
	}
	return minutes15
}

func (r *RayCache) loadWarmStart() ([]*warmLaunchContext, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "loadWarmStart panic: %v %s", r, debug.Stack())
		}
	}()
	info, err := r.AdRayService.GetGloryToken(context.Background(), &ad_ray_thrift.GloryTokenReq{
		Scene: "warm_launch",
	})
	if err != nil {
		return nil, fmt.Errorf("ad_ray GetGloryToken error: %w", err)
	}

	var warmLaunchs []*warmLaunchContext
	for _, item := range info.Data {
		if item == nil {
			continue
		}

		if strs := strings.Split(item.Token, ":"); len(strs) == 3 {
			startTime, err := time.Parse("20060102", strs[0])
			if err != nil {
				continue
			}
			endTime, err := time.Parse("20060102", strs[1])
			if err != nil {
				continue
			}
			warmSecond, err := strconv.ParseInt(strs[2], 10, 64)
			if err != nil {
				continue
			}
			strategy := &warmLaunchContext{
				StartTime:  startTime.Unix(),
				EndTime:    endTime.AddDate(0, 0, 1).Unix(),
				WarmSecond: warmSecond,
			}
			warmLaunchs = append(warmLaunchs, strategy)
		}
	}
	return warmLaunchs, nil
}

func (r *RayCache) asyncLoadWarmStart() {
	for {
		time.Sleep(time.Minute)
		warmStart, err := r.loadWarmStart()
		if err != nil {
			log.Errorf(context.Background(), "loadWarmStart error: %s", err)
			continue
		}
		r.WarmStrategy = warmStart
	}
}
