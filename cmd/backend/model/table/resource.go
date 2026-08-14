package table

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"sort"
	"time"

	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"gorm.io/gorm"
)

type Resource struct {
	ID              int64                  `gorm:"primaryKey;not null;comment:'主键ID'"`
	ConfigID        int64                  `gorm:"type:bigint;index:idx_config;not null;default:0;comment:'配置ID'"`
	Name            string                 `gorm:"type:varchar(50);column:resource_name;not null;default:'';comment:'资源名称'"`
	ClassName       string                 `gorm:"type:varchar(50);not null;default:'';comment:'类别名称'"`
	Type            style.Resource         `gorm:"column:resource_type;index:idx_config;type:varchar(50);not null;default:'';comment:'资源类型'"`
	Description     string                 `gorm:"column:resource_description;type:varchar(255);not null;default:'';comment:'描述'"`
	Link            string                 `gorm:"type:varchar(50);not null;default:'';comment:'资源链接'"`
	Params          []*param.Param         `gorm:"column:params_json;type:json;serializer:json;comment:'可变参数json值'"`
	ExceptionParams *param.ExceptionParams `gorm:"type:json;serializer:json;comment:'异常参数json值'"`
	CreatedAt       time.Time              `gorm:"comment:'创建时间'"`
	UpdatedAt       time.Time              `gorm:"comment:'更新时间'"`
}

func (r *Resource) TableName() string {
	return "all_resource"
}

func (r *Resource) BeforeCreate(tx *gorm.DB) (err error) {

	if len(r.Params) == 0 {
		r.Params = []*param.Param{}
	}
	if r.ExceptionParams == nil {
		r.ExceptionParams = &param.ExceptionParams{}
	}
	return
}

type Resources []*Resource

func (r *Resource) GenerateResourceOption() (resource.Option, error) {
	var params param.Params = r.Params

	option := resource.Option{
		Config: params.ToMap(),
		Name:   r.Name,
		Type:   string(r.Type),
		Driver: r.ClassName,
	}

	return option, nil
}

func (r *Resource) GenerateKVOption() (resource.KVOption, error) {
	var params param.Params = r.Params

	option := resource.KVOption{
		BizConfig: params.ToMap(),
		Name:      r.Name,
		Driver:    r.ClassName,
	}

	return option, nil
}

func (r *Resources) GenerateResourceConfigFile() (*resource.PoolOption, error) {
	var resourceMap = make(map[style.Resource][]resource.Option)
	var kvs []resource.KVOption

	sortResources := *r
	sort.Slice(sortResources, func(i, j int) bool {
		return sortResources[i].Name < sortResources[j].Name
	})

	for _, resourceConfig := range sortResources {
		if resourceConfig.Type == style.KV {
			kv, err := resourceConfig.GenerateKVOption()
			if err != nil {
				return nil, err
			}
			kvs = append(kvs, kv)
			continue
		}
		option, err := resourceConfig.GenerateResourceOption()
		if err != nil {
			return nil, err
		}
		resourceMap[resourceConfig.Type] = append(resourceMap[resourceConfig.Type], option)
	}

	var resourceTypes []style.Resource
	for resourceType := range resourceMap {
		resourceTypes = append(resourceTypes, resourceType)
	}

	sort.Slice(resourceTypes, func(i, j int) bool {
		return string(resourceTypes[i]) < string(resourceTypes[j])
	})

	var resourceOptions []resource.Option
	for _, tye := range resourceTypes {
		resourceOptions = append(resourceOptions, resourceMap[tye]...)
	}
	res := &resource.PoolOption{
		CommonResource: resourceOptions,
		KVResource:     kvs,
	}
	return res, nil
}
