package raycache

import "git.in.zhihu.com/thrift-go/ad_ray_thrift"

type RayCache struct {
	AdRayService ad_ray_thrift.AdRayService

	WarmStrategy    []*warmLaunchContext
	HotAreaStrategy []*hotAreaContext
}

func NewRayCache(service ad_ray_thrift.AdRayService) (*RayCache, error) {
	rayCache := &RayCache{
		AdRayService: service,
	}
	warmStrategy, err := rayCache.loadWarmStart()
	if err != nil {
		return rayCache, err
	}
	rayCache.WarmStrategy = warmStrategy

	hotAreaStrategy, err := rayCache.loadHotArea()
	if err != nil {
		return rayCache, err
	}
	rayCache.HotAreaStrategy = hotAreaStrategy

	go func() {
		rayCache.asyncLoadWarmStart()
		rayCache.asyncLoadHotArea()
	}()
	return rayCache, nil
}
