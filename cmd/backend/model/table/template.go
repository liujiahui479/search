package table

import "time"

type Template struct {
	ID             string         `gorm:"primary_key;auto_increment"`
	BranchName     string         `gorm:"not null"`
	CreatedAt      time.Time      `gorm:"not null"`
	UpdatedAt      time.Time      `gorm:"not null"`
	Author         string         `gorm:"not null"`
	CommitID       string         `gorm:"not null"`
	Ready          TemplateStatus `gorm:"not null"`
	ShadowBranch   string         `gorm:"not null;default:''" json:"shadow_branch"`
	ShadowCommitID string         `gorm:"not null;default:''" json:"shadow_commit_id"`
	ShadowConflict int            `gorm:"not null;default:0" json:"shadow_conflict"`
	BranchVersion  int            `gorm:"not null"`
	Repo           string         `gorm:"not null"`
	CtxMeta        string         `gorm:"not null"`
}

type TemplateStatus int

const (
	TemplateStatusUnknown TemplateStatus = iota
	TemplateStatusNotReady
	TemplateStatusReady
	TemplateStatusDeleted
)

func (Template) TableName() string {
	return "class_template"
}
