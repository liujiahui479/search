package rightslideconfig

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const ApolloKey = "animate_style_right_slide_version_config"

const (
	platformIOS     = "iOS"
	platformAndroid = "Android"
)

type VersionGroup string

const (
	VersionGroupOld VersionGroup = "old"
	VersionGroupNew VersionGroup = "new"
)

type ClientParams struct {
	SwitchTag int64  `json:"switch_tag"`
	Type      int64  `json:"type"`
	ImageFile string `json:"image_file"`
	VideoFile string `json:"video_file"`
	Duration  int64  `json:"duration"`
	Tips      string `json:"tips"`
	Distance  int64  `json:"distance"`
	Delay     int64  `json:"delay"`
}

type Config struct {
	Rate             int                     `json:"rate"`
	PlatformZoneRate map[int64]map[int64]int `json:"platform_zone_ids"`
	ZoneIDs          []int64                 `json:"zone_ids"`
	OldParams        map[string]ClientParams `json:"old_params"`
	NewParams        map[string]ClientParams `json:"new_params"`
}

type Key struct {
	Platform   int64
	AppVersion string
}

type Value struct {
	Rate             int
	PlatformZoneRate map[int64]map[int64]int
	ZoneIDs          []int64
	Params           ClientParams
	VersionGroup     VersionGroup
}

type KV struct {
	VersionKV db.KV[model.LaunchShakeVersionKey, string] `inject:"launchVersionKV"`

	config *Config
}

func (k *KV) InitKV(_ map[string]string) (any, error) {
	if err := apollo.Monitoring("application", ApolloKey, apollo.ParseAsJSON[Config], &k.config); err != nil {
		return nil, err
	}
	return k, nil
}

func (k *KV) Get(ctx context.Context, key Key) (Value, error) {
	if k == nil || k.config == nil {
		return Value{}, db.ErrNotFound
	}

	platform := platformConfigKey(key.Platform)
	if platform == "" {
		return Value{}, db.ErrNotFound
	}
	params, ok := k.config.OldParams[platform]
	if !ok {
		return Value{}, db.ErrNotFound
	}
	group := VersionGroupOld
	if k.useNewParams(ctx, key) {
		if newParams, exists := k.config.NewParams[platform]; exists {
			params = newParams
			group = VersionGroupNew
		}
	}

	return Value{
		Rate:             k.config.Rate,
		PlatformZoneRate: k.config.PlatformZoneRate,
		ZoneIDs:          k.config.ZoneIDs,
		Params:           params,
		VersionGroup:     group,
	}, nil
}

func platformConfigKey(platform int64) string {
	switch platform {
	case model.LaunchShakePlatformIOS:
		return platformIOS
	case model.LaunchShakePlatformAndroid:
		return platformAndroid
	default:
		return ""
	}
}

func (k *KV) Set(context.Context, Key, Value) error {
	return nil
}

func (k *KV) Del(context.Context, Key) error {
	return nil
}

func (k *KV) useNewParams(ctx context.Context, key Key) bool {
	if k.VersionKV == nil {
		return false
	}
	threshold, err := k.VersionKV.Get(ctx, model.LaunchShakeVersionKey{
		Platform: key.Platform,
		Version:  key.AppVersion,
	})
	if err != nil {
		return false
	}

	return !version.Compare(threshold, key.AppVersion)
}
