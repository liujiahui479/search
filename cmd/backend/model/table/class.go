package table

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"time"

	"gorm.io/gorm"
)

type Class struct {
	ID          int64            `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	Repo        string           `gorm:"type:varchar(50);not null;default:'';comment:'模版库地址'" json:"repo"`
	Branch      string           `gorm:"type:varchar(50);not null;default:'';comment:'模版库分支'" json:"branch"`
	CommitID    string           `gorm:"index:idx_class;type:varchar(50);default:''not null;comment:'关联的模版MR的commit哈希值'" json:"-"`
	ClassName   string           `gorm:"type:varchar(50);default:'';not null;comment:'类别名称'" json:"class"`
	Type        string           `gorm:"index:idx_class;column:class_type;index:idx_config;type:varchar(50);not null;default:'';comment:'类别类型'" json:"type"`
	Description string           `gorm:"column:class_description;type:varchar(255);not null;default:'';comment:'描述'" json:"description"`
	Params      *param.MixParams `gorm:"column:params_json;type:json;serializer:json;comment:'可变参数json值'" json:"params"`
	CreatedAt   time.Time        `gorm:"comment:'创建时间'" json:"-"`
	UpdatedAt   time.Time        `gorm:"comment:'更新时间'" json:"-"`
}

func (r *Class) IsValid() bool {
	return r.Repo != "" && r.Branch != "" && r.CommitID != "" && r.ClassName != "" && r.Type != ""
}

func (r *Class) TableName() string {
	return "class"
}

type Classes []*Class

func (r Classes) FindByName(className string) *Class {
	for _, c := range r {
		if c.ClassName == className {
			return c
		}
	}
	return nil
}

func (r *Class) BeforeCreate(tx *gorm.DB) (err error) {

	if r.Params == nil {
		r.Params = &param.MixParams{}
	}
	return nil
}
