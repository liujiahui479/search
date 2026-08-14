package launchshakedb

import (
	"context"
	_ "embed"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"github.com/chenyanchen/db"
)

const (
	launchShakeSingleMaxVersionAndroid     = "10.77.0"
	launchShakeSingleMaxVersionIOS         = "10.101.0"
	launchShakeSingleMaxVersionHarmony     = "10.102.0"
	launchShakeDoubleSameMaxVersionIOS     = "11.1.0"
	launchShakeDoubleSameMaxVersionAndroid = "11.1.0"
)

//go:embed configs/single.json
var defaultSingleConfig []byte

//go:embed configs/double_same.json
var defaultDoubleSameConfig []byte

//go:embed configs/double_pair.json
var defaultDoublePairConfig []byte

//go:embed configs/shake_shake.json
var defaultShakeConfig []byte

type ruleTables struct {
	single     RuleTable
	doubleSame RuleTable
	doublePair RuleTable
	shake      RuleTable
}

type KV struct {
	VersionKV db.KV[model.LaunchShakeVersionKey, string] `inject:"launchVersionKV"`

	PersonalKV db.KV[model.LaunchShakeKey, model.LaunchShake] `inject:"launchPersonalKV"`

	defaultTables ruleTables
}

func (k *KV) Load(ctx context.Context, name string, config map[string]string) error {
	return k.loadDefaultTables()
}

func (k *KV) InitKV(_ map[string]string) (any, error) {
	if err := k.loadDefaultTables(); err != nil {
		return nil, err
	}
	return k, nil
}

func (k *KV) loadDefaultTables() error {
	defaultTables, err := mustLoadDefaultTables()
	if err != nil {
		return err
	}
	k.defaultTables = defaultTables
	return nil
}

func New(versionKV db.KV[model.LaunchShakeVersionKey, string], personalKV db.KV[model.LaunchShakeKey, model.LaunchShake]) (*KV, error) {
	defaultTables, err := mustLoadDefaultTables()
	if err != nil {
		return nil, err
	}
	return &KV{
		VersionKV:     versionKV,
		PersonalKV:    personalKV,
		defaultTables: defaultTables,
	}, nil
}

func mustLoadDefaultTables() (ruleTables, error) {
	single, err := ParseRuleTable(defaultSingleConfig)
	if err != nil {
		return ruleTables{}, fmt.Errorf("parse single launch shake config: %w", err)
	}
	doubleSame, err := ParseRuleTable(defaultDoubleSameConfig)
	if err != nil {
		return ruleTables{}, fmt.Errorf("parse double same launch shake config: %w", err)
	}
	doublePair, err := ParseRuleTable(defaultDoublePairConfig)
	if err != nil {
		return ruleTables{}, fmt.Errorf("parse double pair launch shake config: %w", err)
	}
	shake, err := ParseRuleTable(defaultShakeConfig)
	if err != nil {
		return ruleTables{}, fmt.Errorf("parse shake launch shake config: %w", err)
	}
	return ruleTables{
		single:     single,
		doubleSame: doubleSame,
		doublePair: doublePair,
		shake:      shake,
	}, nil
}

func (k *KV) Get(ctx context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	if k == nil || k.VersionKV == nil {
		return model.LaunchShake{}, db.ErrNotFound
	}
	versionX, err := k.VersionKV.Get(ctx, model.LaunchShakeVersionKey{
		Platform: key.Platform,
		Version:  key.AppVersion,
	})
	if err != nil {
		return model.LaunchShake{}, err
	}
	versionSingle, versionDoubleSame := getVersionByPlatform(key.Platform)
	currVersion := key.AppVersion

	versionClass := model.LaunchShakeVersionClassSingle
	if currVersion != "" {
		if !version.Compare(currVersion, versionSingle) {
			versionClass = model.LaunchShakeVersionClassSingle
		} else if !version.Compare(currVersion, versionDoubleSame) {
			versionClass = model.LaunchShakeVersionClassDoubleSame
		} else if version.Compare(versionX, currVersion) {
			versionClass = model.LaunchShakeVersionClassDoublePairOld
		} else {
			versionClass = model.LaunchShakeVersionClassDoublePairLatest
		}
	}
	key.VersionClass = versionClass
	if key.UsePersonal && k.PersonalKV != nil {
		if personal, err := k.PersonalKV.Get(ctx, key); err == nil {
			return personal, nil
		}
	}
	return k.matchTable(ctx, key)
}

func (k *KV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (k *KV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

func (k *KV) matchTable(ctx context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	if key.IsShake {
		return k.defaultTables.shake.Match(key)
	}
	switch key.VersionClass {
	case model.LaunchShakeVersionClassSingle:
		return k.defaultTables.single.Match(key)
	case model.LaunchShakeVersionClassDoubleSame:
		return k.defaultTables.doubleSame.Match(key)
	case model.LaunchShakeVersionClassDoublePairLatest, model.LaunchShakeVersionClassDoublePairOld:
		return k.defaultTables.doublePair.Match(key)
	default:
		return model.LaunchShake{}, db.ErrNotFound
	}
}

func getVersionByPlatform(platform int64) (singleMaxVersion, doubleSameMaxVersion string) {
	switch platform {
	case model.LaunchShakePlatformIOS:
		return launchShakeSingleMaxVersionIOS, launchShakeDoubleSameMaxVersionIOS
	case model.LaunchShakePlatformAndroid:
		return launchShakeSingleMaxVersionAndroid, launchShakeDoubleSameMaxVersionAndroid
	case model.LaunchShakePlatformHarmony:
		return launchShakeSingleMaxVersionHarmony, launchShakeDoubleSameMaxVersionAndroid
	default:
		return launchShakeSingleMaxVersionAndroid, launchShakeDoubleSameMaxVersionAndroid
	}
}
