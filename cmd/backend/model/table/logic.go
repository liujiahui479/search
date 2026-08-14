package table

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"sort"
	"time"

	"gorm.io/gorm"
)

type Logic struct {
	ID              int64                  `gorm:"primaryKey;not null;comment:'主键ID'"`
	ConfigID        int64                  `gorm:"type:bigint;index:idx_config;not null;default:0;comment:'配置ID'"`
	Name            string                 `gorm:"type:varchar(50);column:resource_name;not null;default:'';comment:'资源名称'"`
	BusinessName    string                 `gorm:"type:varchar(50);column:business_name;not null;default:'unknown';comment:'所属业务线'"`
	ClassName       string                 `gorm:"type:varchar(50);not null;default:'';comment:'类别名称'"`
	Type            style.Logic            `gorm:"column:resource_type;index:idx_config;type:varchar(50);not null;default:'';comment:'资源类型'"`
	Description     string                 `gorm:"column:resource_description;type:varchar(255);not null;default:'';comment:'描述'"`
	Link            string                 `gorm:"column:link;type:varchar(50);not null;default:'';comment:'资源链接'"`
	Params          []*param.Param         `gorm:"column:params_json;type:json;serializer:json;comment:'可变参数json值'"`
	ExceptionParams *param.ExceptionParams `gorm:"type:json;serializer:json;comment:'异常参数json值'"`
	CreatedAt       time.Time              `gorm:"comment:'创建时间'"`
	UpdatedAt       time.Time              `gorm:"comment:'更新时间'"`

	Stage           string `gorm:"column:stage;type:varchar(50);not null;default:'';comment:'配置ID'"`
	LabDomain       string `gorm:"column:lab_domain;type:varchar(50);not null;default:'';comment:'配置ID'"`
	LabParam        string `gorm:"column:lab_param;type:varchar(50);not null;default:'';comment:'配置ID'"`
	LabReverse      int
	LabActive       bool                `gorm:"column:lab_active;type:boolean;not null;default:false;comment:'配置ID'"`
	ConditionActive bool                `gorm:"column:condition_active;type:boolean;not null;default:false;comment:'配置ID'"`
	ConditionEdge   map[string][]string `gorm:"column:condition_edge;type:json;not null;serializer:json;comment:'条件边json值 条件边-[依赖的算子ID]'"`
	Exps            param.ExpParams     `gorm:"column:exps;type:json;not null;serializer:json;comment:'实验参数json值'"`

	ExpBase      string
	ExpGroup     string
	StrategyName string
}

const LabReverseActive = 1
const LabReverseNotActive = 0

type Logics []*Logic

func (r Logics) FindByID(id int64) *Logic {
	for _, item := range r {
		if item.ID == id {
			return item
		}
	}
	return nil
}

func (r Logics) FindByName(name string) *Logic {
	for _, item := range r {
		if item.Name == name {
			return item
		}
	}
	return nil
}

func (r Logics) FindByBusinessName(businessName string) Logics {
	var result Logics
	for _, item := range r {
		if item.BusinessName == businessName {
			result = append(result, item)
		}
	}
	return result
}

func (r Logics) FindByStrategyName(strategyName string) Logics {
	var result Logics
	for _, item := range r {
		if item.StrategyName == strategyName {
			result = append(result, item)
		}
	}
	return result
}

func (r Logics) FindByStrategyGroup(strategyName string, group string) Logics {
	var result Logics
	for _, item := range r {
		if item.StrategyName == strategyName && item.ExpGroup == group {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func (*Logic) TableName() string {
	return "logic"
}

func (model *Logic) BeforeCreate(tx *gorm.DB) (err error) {

	if len(model.Params) == 0 {
		model.Params = []*param.Param{}
	}
	if model.ExceptionParams == nil {
		model.ExceptionParams = &param.ExceptionParams{}
	}
	if model.ConditionEdge == nil {
		model.ConditionEdge = map[string][]string{}
	}
	if model.Exps == nil {
		model.Exps = param.ExpParams{}
	}
	return
}
