package register

import (
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"git.in.zhihu.com/ad-engine/tower/internal/resource/kv"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
)

type BaseClassTable struct {
	logicMetas    map[string]any
	resourceMetas map[string]resource.Meta
	serviceMetas  map[string]service.Meta
	kvMetas       map[string]kv.Meta
}

func NewBaseClassTable() *BaseClassTable {
	return &BaseClassTable{
		logicMetas:    make(map[string]any),
		resourceMetas: make(map[string]resource.Meta),
		serviceMetas:  make(map[string]service.Meta),
		kvMetas:       make(map[string]kv.Meta),
	}
}

func (registry *BaseClassTable) AddResourceMeta(driver string, meta resource.Meta) error {
	_, ok := registry.resourceMetas[driver]
	if ok {
		return errConflict
	}
	registry.resourceMetas[driver] = meta
	return nil
}

func (registry *BaseClassTable) GetResourceMeta(driver string) (resource.Meta, error) {
	meta, ok := registry.resourceMetas[driver]
	if !ok {
		return nil, fmt.Errorf("%v %v", driver, errNotFound)
	}
	return meta, nil
}

func (registry *BaseClassTable) GetKVMeta(name string) (kv.Meta, error) {
	meta, ok := registry.kvMetas[name]
	if !ok {
		return nil, fmt.Errorf("%v %v", name, errNotFound)
	}
	return meta, nil
}

func (registry *BaseClassTable) AddKVMeta(name string, meta kv.Meta) error {
	_, ok := registry.kvMetas[name]
	if ok {
		return errConflict
	}
	registry.kvMetas[name] = meta
	return nil
}

func (registry *BaseClassTable) AddLogicMeta(name string, meta any) error {
	_, ok := registry.logicMetas[name]
	if ok {
		return fmt.Errorf("put meta name %v conflict", name)
	}
	registry.logicMetas[name] = meta
	return nil
}

func (registry *BaseClassTable) AddServiceMeta(name string, meta service.Meta) error {
	_, ok := registry.serviceMetas[name]
	if ok {
		return errConflict
	}
	registry.serviceMetas[name] = meta
	return nil
}

func (registry *BaseClassTable) GetServiceMeta(name string) (service.Meta, error) {
	meta, ok := registry.serviceMetas[name]
	if !ok {
		return nil, fmt.Errorf("%v %v", name, errNotFound)
	}
	return meta, nil
}

func (registry *BaseClassTable) GetLogicMetas() (map[string]any, error) {
	return registry.logicMetas, nil
}
