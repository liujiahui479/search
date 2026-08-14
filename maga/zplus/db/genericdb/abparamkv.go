package genericdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/data/zlab-go/client"
	lab "git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type abParamKV[T any] struct {
	apolloKey string
	labCliKV  db.KV[string, *client.ZlabClient]
	apolloKV  db.KV[string, LabParam[T]]
}

func NewAbParamKV[T any](apolloKey string, labCliKV db.KV[string, *client.ZlabClient]) *abParamKV[T] {
	kv, err := NewApolloKV("abParam", func(bytes []byte) (LabParam[T], error) {
		var v LabParam[T]
		err := json.Unmarshal(bytes, &v)
		return v, err
	})
	if err != nil {
		log.Fatalf(context.Background(), "NewApolloKV failed: %v,apollo key: %v", err, apolloKey)
		return nil
	}
	res := &abParamKV[T]{
		apolloKey: apolloKey,
		labCliKV:  labCliKV,
		apolloKV:  kv,
	}
	return res
}

func (l *abParamKV[T]) Get(ctx context.Context, labUser zplusUser.AbID) (T, error) {
	labParam, err := l.apolloKV.Get(ctx, l.apolloKey)
	if err != nil {
		return labParam.DefaultVal, fmt.Errorf("apollo key: %s, get apollo key: %w", l.apolloKey, err)
	}

	if labParam.LabDomain == "" {
		return labParam.DefaultVal, nil
	}

	cli, err := l.labCliKV.Get(ctx, labParam.LabDomain)
	if err != nil {
		return labParam.DefaultVal, fmt.Errorf("apollo key: %s, domain: %s, get lab domain: %w", l.apolloKey, labParam.LabDomain, err)
	}

	labGroup := cli.GetParam(&lab.UserContext{ClientID: labUser.ClientID, MemberID: labUser.MemberID}, labParam.LabID, "")

	if labGroup == "" {
		return labParam.DefaultVal, nil
	}

	val, ok := labParam.Mapping[labGroup]
	if !ok {
		return labParam.DefaultVal, fmt.Errorf("apollo key: %s, labGroup: %s not found", l.apolloKey, labGroup)
	}

	return val, nil
}

func (l *abParamKV[T]) Set(ctx context.Context, labUser zplusUser.AbID, v T) error {
	return nil
}

func (l *abParamKV[T]) Del(ctx context.Context, labUser zplusUser.AbID) error {
	return nil
}

type LabParam[T any] struct {
	LabDomain  string
	LabID      string
	DefaultVal T
	Mapping    map[string]T
}
