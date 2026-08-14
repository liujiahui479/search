package launchversion

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	versionThresholdT    = 400000
	versionRedisKeyFmt   = "ad_brand_client_version:%s:%s"
	versionRefreshPeriod = time.Hour
)

type platformThresholds struct {
	ios     string
	android string
	harmony string
}

type platformRedisKey struct {
	platform int64
	name     string
}

var trackedPlatforms = []platformRedisKey{
	{platform: model.LaunchShakePlatformIOS, name: "iOS"},
	{platform: model.LaunchShakePlatformAndroid, name: "Android"},
	{platform: model.LaunchShakePlatformHarmony, name: "HarmonyOS"},
}

type KV struct {
	RDB redis.Client `inject:"redis"`

	thresholds atomic.Pointer[platformThresholds]
}

func (v *KV) InitKV(_ map[string]string) (any, error) {
	v.refresh()
	go v.asyncRefresh()
	return v, nil
}

func (v *KV) Get(_ context.Context, key model.LaunchShakeVersionKey) (string, error) {
	thresholds := v.thresholds.Load()
	if thresholds == nil {
		return "", nil
	}
	switch key.Platform {
	case model.LaunchShakePlatformIOS:
		return thresholds.ios, nil
	case model.LaunchShakePlatformAndroid:
		return thresholds.android, nil
	case model.LaunchShakePlatformHarmony:
		return thresholds.harmony, nil
	default:
		return "", nil
	}
}

func (v *KV) Set(context.Context, model.LaunchShakeVersionKey, string) error {
	return nil
}

func (v *KV) Del(context.Context, model.LaunchShakeVersionKey) error {
	return nil
}

func (v *KV) asyncRefresh() {
	ticker := time.NewTicker(versionRefreshPeriod)
	defer ticker.Stop()
	for range ticker.C {
		v.refresh()
	}
}

func (v *KV) refresh() {
	next := platformThresholds{}
	if current := v.thresholds.Load(); current != nil {
		next = *current
	}

	for _, p := range trackedPlatforms {
		key := fmt.Sprintf(versionRedisKeyFmt, yesterday(), p.name)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		all, err := v.RDB.HGetAll(ctx, key).Result()
		cancel()
		if err != nil {
			log.Errorf(context.Background(), "[launchversion.KV] HGetAll %s error: %v", p.name, err)
			continue
		}

		x, err := computeThreshold(all)
		if err != nil {
			log.Warnf(context.Background(), "[launchversion.KV] computeThreshold %s: %v", p.name, err)
			x = ""
		}
		switch p.platform {
		case model.LaunchShakePlatformIOS:
			next.ios = x
		case model.LaunchShakePlatformAndroid:
			next.android = x
		case model.LaunchShakePlatformHarmony:
			next.harmony = x
		}
	}
	v.thresholds.Store(&next)
}

func computeThreshold(data map[string]string) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	sorted := make([]string, 0, len(data))
	for ver, countStr := range data {
		if hasLetter(ver) {
			continue
		}
		count, err := strconv.ParseInt(countStr, 10, 64)
		if err != nil || count < 1000 {
			continue
		}
		sorted = append(sorted, ver)
	}
	sort.Slice(sorted, func(i, j int) bool {
		return compareVersion(sorted[i], sorted[j]) < 0
	})

	x := ""
	for i := len(sorted) - 1; i >= 0; i-- {
		if i+2 >= len(sorted) {
			continue
		}
		count, err := strconv.ParseInt(data[sorted[i+2]], 10, 64)
		if err != nil {
			continue
		}
		if count > versionThresholdT {
			x = sorted[i]
			break
		}
	}
	return x, nil
}

func compareVersion(a, b string) int {
	as := strings.Split(strings.TrimSpace(a), ".")
	bs := strings.Split(strings.TrimSpace(b), ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		ai, aok := versionPart(as, i)
		bi, bok := versionPart(bs, i)
		if aok && bok {
			if ai < bi {
				return -1
			}
			if ai > bi {
				return 1
			}
			continue
		}
		ap := partString(as, i)
		bp := partString(bs, i)
		if ap < bp {
			return -1
		}
		if ap > bp {
			return 1
		}
	}
	return 0
}

func versionPart(parts []string, idx int) (int, bool) {
	if idx >= len(parts) || parts[idx] == "" {
		return 0, true
	}
	v, err := strconv.Atoi(parts[idx])
	return v, err == nil
}

func partString(parts []string, idx int) string {
	if idx >= len(parts) {
		return ""
	}
	return parts[idx]
}

func yesterday() string {
	return time.Now().AddDate(0, 0, -1).Format("20060102")
}

func hasLetter(s string) bool {
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}
