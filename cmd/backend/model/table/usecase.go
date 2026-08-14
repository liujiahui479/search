package table

import (
	"time"
)

type UseCase struct {
	ID        string     `gorm:"type:varchar(200);not null;default:'';primary_key" json:"id"`
	CaseName  string     `gorm:"type:varchar(200);not null;default:'';uniqueIndex:uniq_id" json:"case_name"`
	TaskID    string     `gorm:"type:varchar(200);not null;default:'';uniqueIndex:uniq_id" json:"task_id"`
	State     CaseStatus `gorm:"type:bigint(20);not null;default:0" json:"state"`
	Env       string     `gorm:"type:varchar(200);not null;default:''" json:"env"`
	Request   string     `gorm:"type:text;null" json:"request"`
	Response  string     `gorm:"type:text;null" json:"response"`
	CreatedAt time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
	Version   int64      `gorm:"type:bigint(20);not null;default:0" json:"version"`
	Duration  string     `gorm:"type:varchar(50)" json:"duration"`
	SourceID  string     `gorm:"type:varchar(200);not null;default:''" json:"source_id"`
	Condition string     `gorm:"type:varchar(200);column:case_condition;not null;default:''" json:"condition"`
	Rule      string     `gorm:"type:text;null" json:"rule"`
	Stable    int64      `gorm:"type:bigint(20);not null;default:0" json:"stable"`
	CtxLog    string     `gorm:"type:text;null" json:"ctx_log"`
}

func (UseCase) TableName() string {
	return "use_case"
}

type CaseStatus int

const (
	CaseStatus_NotExecuted CaseStatus = 0
	CaseStatus_Running     CaseStatus = 1
	CaseStatus_Success     CaseStatus = 2
	CaseStatus_Failed      CaseStatus = 3
	CaseStatus_Pending     CaseStatus = 4
	CaseStatus_Validated   CaseStatus = 5
	CaseStatus_Invalidated CaseStatus = 6
)
