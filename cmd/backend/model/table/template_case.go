package table

import "time"

type TemplateCase struct {
	ID            string    `gorm:"type:varchar(200);not null;default:'';primary_key" json:"id"`
	Name          string    `gorm:"type:varchar(200);column:template_case_name;not null;default:'';uniqueIndex:uniq_id" json:"name"`
	CreatedAt     time.Time `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt     time.Time `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
	AppID         int64     `gorm:"type:bigint(20);not null;default:0;uniqueIndex:uniq_id" json:"app_id"`
	Request       string    `gorm:"type:text" json:"request"`
	Description   string    `gorm:"type:text;column:case_description" json:"description"`
	ConditionID   int64     `gorm:"type:bigint(20);not null;default:0;uniqueIndex:uniq_id" json:"condition_id"`
	Stable        int64     `gorm:"type:bigint(20);not null;default:0" json:"stable"`
	ConditionName string    `gorm:"type:varchar(200);not null;default:''" json:"condition_name"`
	AppName       string    `gorm:"type:varchar(200);not null;default:''" json:"app_name"`
	Author        string    `gorm:"type:varchar(200);not null;default:''" json:"author"`
	Rule          string    `gorm:"type:text" json:"rule"`
}

func (TemplateCase) TableName() string {
	return "template_case"
}
