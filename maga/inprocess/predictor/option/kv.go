package option

import (
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/abdb"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/chenyanchen/db/cachekv"
)

type KV struct {
	Source string `yaml:"source"`

	Cache `yaml:"cache"`

	Redis string `yaml:"redis"`

	Expire time.Duration `yaml:"expire"`

	FeatureService string `yaml:"featureService"`

	TagService string `yaml:"tagService"`

	SceneCode string `yaml:"sceneCode"`

	AppGroupCode string `yaml:"appGroupCode"`

	Service string `yaml:"service"`

	AbParam []abdb.AbParam `yaml:"abParam"`

	ZoneTimeouts map[string]string `yaml:"zoneTimeouts"`

	DefaultTimeout time.Duration `yaml:"defaultTimeout"`
}

type Cache struct {
	Policy   string        `yaml:"policy"`
	Capacity int           `yaml:"capacity" validate:"required_with=Policy"`
	TTL      time.Duration `yaml:"ttl"`
	Smooth   bool          `yaml:"smooth"`

	TaskTimeOut     time.Duration `yaml:"taskTimeOut"`
	TaskCapacity    int64         `yaml:"taskCapacity"`
	ProcessPageSize int64         `yaml:"processPageSize"`
	SrcLimitBySec   float64       `yaml:"srcLimitBySec"`
}

const (
	cachePolicyNone = ""
	cachePolicyLRU  = "lru"
	cachePolicyLFU  = "lfu"
	cachePolicyMRU  = "mru"
)

func NewCache[K comparable, V any](name string, opt Cache, source db.KV[K, V]) (db.KV[K, V], error) {
	opts, err := generateOptions[K, V](name, opt)
	if err != nil {
		return nil, err
	}
	if source != nil {
		opts = append(opts, cachekv.WithSource(source))
	}
	return cachekv.New[K, V](opts...), nil
}

func NewBatchKV[K comparable, V any](name string, opt Cache, source db.BatchKV[K, V]) (db.BatchKV[K, V], error) {
	opts, err := generateOptions[K, V](name, opt)
	if err != nil {
		return nil, err
	}
	return cachekv.NewBatch(source, opts...), nil
}

func generateOptions[K comparable, V any](name string, config Cache) ([]cachekv.Option[K, V], error) {
	opts := make([]cachekv.Option[K, V], 0, 3)
	opts = append(opts, cachekv.WithTelemetryFunc[K, V](func(_ K, scene string) {
		cacheTelemetry(name, config, scene)
	}))
	switch config.Policy {
	case cachePolicyNone:
	case cachePolicyLRU:
		opts = append(opts, cachekv.AsLRU[K, V](config.Capacity))
	case cachePolicyLFU:
		opts = append(opts, cachekv.AsLFU[K, V](config.Capacity))
	case cachePolicyMRU:
		opts = append(opts, cachekv.AsMRU[K, V](config.Capacity))
	default:
		return nil, fmt.Errorf("invalid cache policy: %s", config.Policy)
	}
	if config.TTL > 0 {
		if config.Smooth {
			opts = append(opts, cachekv.WithSmoothExpires[K, V](config.TTL))
		} else {
			opts = append(opts, cachekv.WithExpires[K, V](config.TTL))
		}
	}
	return opts, nil
}

func cacheTelemetry(name string, opt Cache, scene string) {
	statsd.Increment(strings.Join([]string{
		"plutus-predictor",
		"kv.cache", name,
		"policy", opt.Policy,
		"ttl", opt.TTL.String(),
		"scene", scene,
	}, "."))
}
