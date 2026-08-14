package view

import (
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
)

type ServiceList struct {
	Apps []table2.App `json:"apps"`
}
type ConfigList struct {
	Configs []table2.Config `json:"configs"`
}

type ConfigDetail struct {
	Service   table2.Service    `json:"service"`
	Resources []table2.Resource `json:"resources"`
	Logics    []table2.Logic    `json:"logics"`
	Graph     string            `json:"graph"`
}

type ClassInfo struct {
	BranchName string `json:"branch_name"`
	CommitID   string `json:"commit_id"`
	Status     int    `json:"status"`
}

type Response struct {
	Payload any      `json:"payload"`
	Msg     BizError `json:"msg"`
}

type ConfigPushResult struct {
	Conflict bool     `json:"conflict"`
	Nochange bool     `json:"nochange"`
	CommitID string   `json:"commit_id"`
	Commands []string `json:"commands,omitempty"`
}

type BizError struct {
	Code int    `json:"code"`
	Msg  string `json:"content"`
}

type Request struct {
	ConfigID  int64             `json:"config_id"`
	Service   table2.Service    `json:"service"`
	Resources []table2.Resource `json:"resources"`
	Logics    []table2.Logic    `json:"logics"`
	Graph     []table2.Graph    `json:"graph"`
}

type QueryParam struct {
	APPID            int64    `form:"appID"`
	Class            string   `form:"class"`
	BaseID           int64    `form:"baseID"`
	CommitID         string   `form:"commitID"`
	ConfigID         int64    `form:"configID"`
	Name             string   `form:"name"`
	BusinessName     string   `form:"businessName"`
	InitPath         string   `form:"initPath"`
	Type             string   `form:"type"`
	Author           string   `form:"author"`
	GroupName        string   `form:"groupName"`
	LogicPath        string   `form:"logicPath"`
	KVPath           string   `form:"kvPath"`
	ResourcePath     string   `form:"resourcePath"`
	TestTaskID       string   `form:"testTaskID"`
	UseCaseID        string   `form:"useCaseID"`
	LogicName        string   `form:"logicName"`
	BranchName       string   `form:"branchName"`
	ConditionID      int64    `form:"conditionID"`
	TemplateID       int64    `form:"templateID"`
	UseCaseIDs       []string `form:"useCaseIDs"`
	Page             int      `form:"page" json:"page"`
	PageSize         int      `form:"page_size" json:"page_size"`
	Limit            int      `form:"maxLimit" json:"max_limit,omitempty"`
	StrategyName     string   `form:"strategyName"`
	ExpGroup         string   `form:"expGroup"`
	ExpBaseLogicName string   `form:"expBaseLogicName"`
	SandBox          string   `form:"sandBox"`
}

type CloudParam struct {
	CloudAppName string `form:"cloudAppName"`
}

type UseCaseBatchAddParam struct {
	UseCaseID  string   `form:"useCaseID" json:"useCaseID"`
	TestTaskID string   `form:"testTaskID" json:"testTaskID"`
	TemplateID string   `form:"templateID" json:"templateID"`
	AppID      int64    `form:"appID" json:"appID"`
	UseCaseIDs []string `form:"useCaseIDs" json:"useCaseIDs"`
}
