package table

type Log struct {
	ID        int64  `gorm:"primaryKey;autoIncrement:true"`
	TaskID    string `gorm:"not null;comment:'任务ID'"`
	Level     int    `gorm:"not null;column:log_level;comment:'日志级别'"`
	Timestamp int64  `gorm:"not null;column:log_timestamp;comment:'创建时间'"`
	Content   string `gorm:"not null;comment:'日志内容'"`
	Index     int64  `gorm:"not null;column:log_index;comment:'序号';column:log_index"`
	Version   int64  `gorm:"not null;comment:'版本号'"`
}

type Logs []*Log

func (l Log) TableName() string {
	return "log"
}
