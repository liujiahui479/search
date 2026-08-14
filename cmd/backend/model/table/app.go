package table

import "time"

type App struct {
	ID              int64     `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	Name            string    `gorm:"type:varchar(50);column:app_name;not null;comment:'应用名称';default:''" json:"name"`
	Description     string    `gorm:"type:varchar(255);column:app_description;not null;comment:'描述';default:''" json:"description"`
	CloudName       string    `gorm:"type:varchar(256);column:cloud_name;not null;comment:'云效服务';default:''" json:"cloud_name"`
	UnitName        string    `gorm:"type:varchar(256);column:unit_name;not null;comment:'云效单元';default:''" json:"unit_name"`
	TestServiceAddr string    `gorm:"type:varchar(256);column:test_service_addr;not null;comment:'测试服务地址';default:''" json:"test_service_addr"`
	CreatedAt       time.Time `gorm:"comment:'创建时间'" json:"-"`
	UpdatedAt       time.Time `gorm:"comment:'更新时间'" json:"-"`
}

func (App) TableName() string {
	return "app"
}
