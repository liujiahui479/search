package auto_class_table

import (
	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"git.in.zhihu.com/ad-engine/tower/internal/resource/kv"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
)

type ClassTable interface {
	AddResourceMeta(driver string, meta resource.Meta) error
	AddKVMeta(name string, meta kv.Meta) error
	AddLogicMeta(name string, meta any) error
	AddServiceMeta(name string, meta service.Meta) error
}
