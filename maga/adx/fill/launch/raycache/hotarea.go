package raycache

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/thrift-go/ad_ray_thrift"
)

type hotAreaContext struct {
	*ad_ray_thrift.LaunchAreaStrategy
	BuiltIPMaps       map[string]struct{}
	BlackListCityMaps map[int64]struct{}
}

func (r *RayCache) GetHotAreaStrategy() []*hotAreaContext {
	return r.HotAreaStrategy
}

func (r *RayCache) loadHotArea() ([]*hotAreaContext, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "loadHotArea panic: %v %s", r, debug.Stack())
		}
	}()
	info, err := r.AdRayService.GetLaunchHotArea(context.Background(), &ad_ray_thrift.LaunchAreaReq{})
	if err != nil {
		return nil, fmt.Errorf("ad_ray GetLaunchHotArea error: %w", err)
	}
	strategys := make([]*hotAreaContext, 0, len(info))
	for _, item := range info {

		builtIPMaps := make(map[string]struct{}, len(item.BuiltIps))
		for _, ip := range item.BuiltIps {
			builtIPMaps[ip] = struct{}{}
		}

		blackListCitys := make(map[int64]struct{}, len(item.BlacklistCitys))
		for _, city := range item.BlacklistCitys {
			blackListCitys[city] = struct{}{}
		}
		strategy := &hotAreaContext{
			LaunchAreaStrategy: item,
			BuiltIPMaps:        builtIPMaps,
			BlackListCityMaps:  blackListCitys,
		}
		strategys = append(strategys, strategy)
	}
	return strategys, nil
}

func (r *RayCache) asyncLoadHotArea() {
	for {
		time.Sleep(time.Minute)
		hotArea, err := r.loadHotArea()
		if err != nil {
			statsd.Increment("ad-assigner-tower.err.hot_area.rpc")
			log.Errorf(context.Background(), "loadHotArea error: %s", err)
			continue
		}
		r.HotAreaStrategy = hotArea
	}
}
