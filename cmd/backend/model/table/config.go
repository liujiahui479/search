package table

import "time"

type Config struct {
	ID          int64     `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	AppID       int64     `gorm:"type:bigint;index;not null;default:0;comment:'应用ID'" json:"app_id"`
	ClassBranch string    `gorm:"type:varchar(255);not null;comment:'模版库分支'" json:"template_branch"`
	TemplateID  string    `gorm:"type:varchar(255);not null;comment:'模版ID'" json:"template_id"`
	Name        string    `gorm:"type:varchar(255);column:config_name;not null;comment:'配置名称'" json:"name"`
	Author      string    `gorm:"type:varchar(255);not null;comment:'作者'" json:"author"`
	CreatedAt   time.Time `gorm:"comment:'创建时间'" json:"created_at"`
	UpdatedAt   time.Time `gorm:"comment:'更新时间'" json:"updated_at"`
	Description string    `gorm:"type:varchar(255);column:config_description;not null;comment:'描述'" json:"description"`
	MRAddr      string    `gorm:"type:varchar(255);column:mr_addr;not null;comment:'合并请求地址'" json:"mr_url"`
	MRBranch    string    `gorm:"type:varchar(255);not null;comment:'合并请求分支'" json:"-"`
	MRStatus    MRStatus  `gorm:"not null;comment:'状态'" json:"mr_status"`
	Online      bool      `gorm:"not null;comment:'是否线上配置'" json:"online"`
}

func (Config) TableName() string {
	return "config"
}

type MRStatus int8

const (
	MRStatusNotReady MRStatus = iota
	MRStatusGenerated
	MRStatusMerged
)
