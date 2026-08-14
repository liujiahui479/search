package register

import (
	"context"
	"errors"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/internal/resource/logic"
	"git.in.zhihu.com/ad-engine/tower/maga"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/filter"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/merge"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/split"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/user"
	"reflect"
	"regexp"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/auto_class_table"
	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"git.in.zhihu.com/ad-engine/tower/internal/resource/kv"
	"git.in.zhihu.com/ad-engine/tower/internal/service"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/logics"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/logics/logic_store"
)

type MetaRegistry struct {
	classTable *BaseClassTable

	resourceOptions map[string]resource.Option
	kvOptions       map[string]resource.KVOption
	loadingResource map[string]struct{}
	resourcePool    map[string]any
}

func NewMetaRegistry() *MetaRegistry {
	classTable := NewBaseClassTable()

	auto_class_table.Register(classTable)
	return &MetaRegistry{
		resourceOptions: make(map[string]resource.Option),
		kvOptions:       make(map[string]resource.KVOption),
		loadingResource: make(map[string]struct{}),
		resourcePool:    make(map[string]any),
		classTable:      classTable,
	}
}

func (registry *MetaRegistry) RegistryResource(config *service.Option) error {
	for _, opt := range config.Resource.CommonResource {
		if err := registry.registerResourceOption(opt); err != nil {
			return err
		}
	}
	for _, opt := range config.Resource.KVResource {
		if err := registry.registerKVOption(opt); err != nil {
			return err
		}
	}

	return nil
}

func (registry *MetaRegistry) GetResource(name string) (any, error) {
	res, ok := registry.resourcePool[name]
	if ok {
		return res, nil
	}

	return registry.loadResource(name)
}

func (registry *MetaRegistry) GetService(name string) (service.Meta, error) {
	res, ok := registry.classTable.serviceMetas[name]
	if !ok {
		return nil, fmt.Errorf("get service name %v not found", name)
	}
	return res, nil
}

func (registry *MetaRegistry) registerResourceOption(opt resource.Option) error {
	if registry.hasResourceOption(opt.Name) {
		return errors.New("resource name conflict:" + opt.Name)
	}
	registry.resourceOptions[opt.Name] = opt
	return nil
}

func (registry *MetaRegistry) registerKVOption(opt resource.KVOption) error {
	if registry.hasResourceOption(opt.Name) {
		return errors.New("resource name conflict:" + opt.Name)
	}
	registry.kvOptions[opt.Name] = opt
	return nil
}

func (registry *MetaRegistry) hasResourceOption(name string) bool {
	if _, ok := registry.resourceOptions[name]; ok {
		return true
	}
	_, ok := registry.kvOptions[name]
	return ok
}

func (registry *MetaRegistry) loadResource(name string) (any, error) {
	if _, ok := registry.loadingResource[name]; ok {
		return nil, fmt.Errorf("circular resource dependency detected: %s", name)
	}
	registry.loadingResource[name] = struct{}{}
	defer delete(registry.loadingResource, name)

	if opt, ok := registry.resourceOptions[name]; ok {
		return registry.initResource(opt)
	}
	if opt, ok := registry.kvOptions[name]; ok {
		return registry.initKVResource(opt)
	}
	return nil, fmt.Errorf("get resource name %v not found", name)
}

func (registry *MetaRegistry) initResource(opt resource.Option) (any, error) {
	meta, err := registry.classTable.GetResourceMeta(opt.Driver)
	if err != nil {
		return nil, err
	}

	instance, err := meta.GenerateResource(opt.Name, opt.Config)
	if err != nil {
		return nil, err
	}
	registry.resourcePool[opt.Name] = instance
	return instance, nil
}

func (registry *MetaRegistry) initKVResource(opt resource.KVOption) (any, error) {
	kvMeta, err := registry.classTable.GetKVMeta(opt.Driver)
	if err != nil {
		return nil, err
	}

	newInstance := reflect.New(reflect.TypeOf(kvMeta).Elem()).Interface()
	if err := InjectResource(newInstance, opt.BizConfig, registry); err != nil {
		return nil, fmt.Errorf("inject kv %s err: %v", opt.Name, err)
	}
	newInstance, err = newInstance.(kv.Meta).InitKV(opt.BizConfig)
	if err != nil {
		return nil, fmt.Errorf("init kv %s err: %v", opt.Name, err)
	}
	registry.resourcePool[opt.Name] = newInstance
	return newInstance, nil
}

func (registry *MetaRegistry) RegistryLogic() error {
	metas, _ := registry.classTable.GetLogicMetas()

	for name, meta := range metas {
		err := registry.putMeta(meta)
		if err != nil {
			return fmt.Errorf("register logic: %s err: %v", name, err)
		}
	}
	return nil
}

func (registry *MetaRegistry) putMeta(meta any) error {
	var zagLogicType any
	var newTemplateLogic middleware.GenerateParent
	switch meta.(type) {
	case maga.Filter:
		zagLogicType = &filter.FilterParentLogic{}
		newTemplateLogic = filter.NewFilterParentLogic

	case maga.Recall:
		zagLogicType = &recall.RecallParentLogic{}
		newTemplateLogic = recall.NewRecallParentLogic

	case maga.User:
		zagLogicType = &user.UserParentLogic{}
		newTemplateLogic = user.NewUserParentLogic

	case maga.Split:
		zagLogicType = &split.SplitParentLogic{}
		newTemplateLogic = split.NewSplitParentLogic

	case maga.Mapping:
		zagLogicType = &mapping.MappingParentLogic{}
		newTemplateLogic = mapping.NewMappingParentLogic

	case maga.Merge:
		zagLogicType = &merge.MergeParentLogic{}
		newTemplateLogic = merge.NewMergeParentLogic

	case logic.Meta:
		zagLogicType = meta
		newTemplateLogic = logic.NewInitLogic

	default:
		return fmt.Errorf("unknown logic type: %T", meta)
	}

	logic_store.PutLogicByLogicName(generateClassName(meta), zagLogicType.(logics.BasicLogicToNode[modelContext.Context, modelUser.User, modelItem.Item]), func(name string, config map[string]string) interface{} {
		newMeta := reflect.New(reflect.TypeOf(meta).Elem()).Interface()
		err := InjectResource(newMeta, config, registry)
		ctx := context.Background()
		if err != nil {
			log.Fatal(ctx, errors.Join(fmt.Errorf("name %s err:%v", name, errInjection), err))
		}
		if load, ok := newMeta.(maga.Load); ok {
			err := load.Load(ctx, name, config)
			if err != nil {
				log.Fatal(ctx, errors.Join(fmt.Errorf("name %s err:%v", name, errInjection), err))
			}
		}
		userLogic, err := newTemplateLogic(name, config, newMeta)
		if err != nil {
			log.Fatal(ctx, errors.Join(fmt.Errorf("name %s err:%v", name, errInjection), err))
		}
		return userLogic
	})
	return nil
}

func generateClassName(meta any) string {
	logicStructType := reflect.TypeOf(meta)
	fullName := logicStructType.Elem().PkgPath() + "." + logicStructType.Elem().Name()
	fullName = strings.ReplaceAll(fullName, "git.in.zhihu.com/", "")
	rg := regexp.MustCompile(`\[([^{}]*)]`)
	className := rg.ReplaceAllString(fullName, "")
	return className
}

var errConflict = errors.New("put meta name conflict")
var errNotFound = errors.New("meta not found")
var errInjection = errors.New("logic inject")
