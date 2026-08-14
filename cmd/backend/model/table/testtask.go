package table

import "time"

type TestTask struct {
	ID           string     `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	TaskName     string     `gorm:"type:varchar(255);column:task_name;not null;comment:'任务名称'" json:"task_name"`
	ConfigID     int64      `gorm:"type:bigint;index:idx_config;not null;default:0;comment:'配置ID'" json:"config_id"`
	Version      int64      `gorm:"type:bigint;column:version;not null;default:0;comment:'版本'" json:"version"`
	CommitID     string     `gorm:"type:varchar(255);not null;comment:'关联的模版MR的commit哈希值'" json:"-"`
	State        TaskStatus `gorm:"not null;comment:'状态'" json:"state"`
	CreatedAt    time.Time  `gorm:"comment:'创建时间'" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"comment:'更新时间'" json:"updated_at"`
	CollectedCtx string     `gorm:"type:text;comment:'CollectedCtx'"`
}

func (TestTask) TableName() string {
	return "test_task"
}

type TaskStatus int

const (
	TaskStatus_Init TaskStatus = 1

	TaskStatus_Initializing        TaskStatus = 100
	TaskStatus_InitializingSuccess TaskStatus = 101
	TaskStatus_InitializingFail    TaskStatus = -102

	TaskStatus_Building        TaskStatus = 200
	TaskStatus_BuildingSuccess TaskStatus = 201
	TaskStatus_BuildingFail    TaskStatus = -202

	TaskStatus_ServiceRunning        TaskStatus = 300
	TaskStatus_ServiceRunningSuccess TaskStatus = 301
	TaskStatus_ServiceRunningFail    TaskStatus = -302

	TaskStatus_CaseRunning        TaskStatus = 400
	TaskStatus_CaseRunningSuccess TaskStatus = 401
	TaskStatus_CaseRunningFail    TaskStatus = -402

	TaskStatus_Finished TaskStatus = 500
	TaskStatus_Canceled TaskStatus = -501
)
