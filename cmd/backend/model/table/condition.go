package table

import "time"

type Condition struct {
	ID         int64     `gorm:"primaryKey;not null" json:"id"`
	Name       string    `gorm:"type:varchar(200);column:condition_name;not null;default:''" json:"name"`
	AppID      int64     `gorm:"type:bigint(20);not null;default:0" json:"app_id"`
	AppName    string    `gorm:"type:varchar(200);not null;default:'';" json:"app_name"`
	SourceName string    `gorm:"type:varchar(200);not null;default:'';" json:"source_name"`
	SourceID   int64     `gorm:"type:bigint(20);not null;default:0;" json:"source_id"`
	Desc       string    `gorm:"type:varchar(200);column:condition_desc;not null;default:'';" json:"desc"`
	CreatedAt  time.Time `gorm:"type:timestamp;not null" json:"created_at"`
	UpdatedAt  time.Time `gorm:"type:timestamp;not null" json:"updated_at"`
	Version    string    `gorm:"type:varchar(200);not null;default:'';uniqueIndex:uniq_id" json:"version"`
}

func (Condition) TableName() string {
	return "case_condition"
}
