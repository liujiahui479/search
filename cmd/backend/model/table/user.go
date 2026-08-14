package table

import (
	"time"
)

type User struct {
	ID        int64      `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	Name      string     `gorm:"column:user_name;type:varchar(50);not null;default:'';comment:名称" json:"name"`
	Email     string     `gorm:"type:varchar(100);not null;default:'';comment:邮箱" json:"email"`
	CreatedAt *time.Time `gorm:"comment:'创建时间'" json:"-"`
	UpdatedAt *time.Time `gorm:"comment:'更新时间'" json:"-"`
}

func (*User) TableName() string {
	return "all_user"
}
