package featuresetdb

import (
	"context"
	"hash/fnv"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"
)

type Balancer struct {
	Instances []db.KV[Key, *feature.FeatureSet]
	Instance1 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV1"`
	Instance2 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV2"`
	Instance3 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV3"`
	Instance4 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV4"`
	Instance5 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV5"`
	Instance6 db.KV[Key, *feature.FeatureSet] `inject:"featureSetKV6"`

	SplitPercent uint32 `inject:"splitPercent"`
}

func (b *Balancer) InitKV(config map[string]string) (any, error) {
	b.Instances = []db.KV[Key, *feature.FeatureSet]{
		b.Instance1,
		b.Instance2,
		b.Instance3,
		b.Instance4,
		b.Instance5,
		b.Instance6,
	}
	return b, nil
}

func NewBalancer(splitPercent uint32, instances ...db.KV[Key, *feature.FeatureSet]) *Balancer {
	return &Balancer{
		Instances:    instances,
		SplitPercent: splitPercent,
	}
}

func (b *Balancer) _select(requestID string) db.KV[Key, *feature.FeatureSet] {
	hashInstance := fnv.New32a()
	_, err := hashInstance.Write([]byte(requestID))
	if err != nil {
		return b.Instances[0]
	}
	tail := hashInstance.Sum32() % 100 //nolint:mnd // 我也不知道为啥要对100取模，而不直接对 Redis 实例数量取模

	for i, kv := range b.Instances {
		times := uint32(i + 1)
		if tail < b.SplitPercent*times {
			return kv
		}
	}

	return b.Instances[len(b.Instances)-1]
}

func (b *Balancer) Get(ctx context.Context, k Key) (*feature.FeatureSet, error) {
	return b._select(k.RequestID).Get(ctx, k)
}

func (b *Balancer) Set(ctx context.Context, k Key, v *feature.FeatureSet) error {
	return b._select(k.RequestID).Set(ctx, k, v)
}

func (b *Balancer) Del(ctx context.Context, k Key) error {
	return b._select(k.RequestID).Del(ctx, k)
}
