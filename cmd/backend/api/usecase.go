package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"io/ioutil"
	"net/http"
	"sort"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"git.in.zhihu.com/go/base/telemetry/log"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xeipuuv/gojsonschema"
)

type UseCaseParam struct {
	ID          string
	Name        string
	Environment string
	Status      table2.CaseStatus
}

type LogEntry struct {
	NodeName     string `json:"NodeName"`
	LogStr       string `json:"LogStr"`
	LogWriteTime int64  `json:"LogWriteTime"`
}

type LogMap struct {
	Biz []*LogEntry `json:"biz"`
}

type LogDetail struct {
	LogWriteTime int64
	NodeName     string
	Type         string
	SessionID    string
	GraphName    string
	LogicName    string
	Content      string
}

type TimingInfoEntry []string

type LogData struct {
	AppName        string            `json:"AppName"`
	UnitName       string            `json:"UnitName"`
	BusinessName   string            `json:"BusinessName"`
	GraphName      string            `json:"GraphName"`
	Version        string            `json:"Version"`
	RequestId      string            `json:"RequestId"`
	WriteTimestamp int64             `json:"WriteTimestamp"`
	LogMap         LogMap            `json:"LogMap"`
	RuntimeImgPath string            `json:"RuntimeImgPath"`
	TimingInfo     []TimingInfoEntry `json:"TimingInfo"`
}

func (r *api) GetTestTaskList(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var tasks []*table2.TestTask
	if err := r.db.Find(&tasks, "config_id = ?", req.ConfigID).Error; err != nil {
		c.JSON(404, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(tasks))
}

func (r *api) GetUseCaseList(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCases []*table2.UseCase
	if err := r.db.Where("task_id = ?", req.TestTaskID).Find(&useCases).Error; err != nil {
		c.JSON(404, r.createResponseWithErr(err))
		return
	}

	sort.Slice(useCases, func(i, j int) bool {
		return useCases[i].CreatedAt.After(useCases[j].CreatedAt)
	})

	c.JSON(200, r.createResponseWithPayload(useCases))
}

func (r *api) GetSimpleUseCaseList(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCases []*table2.UseCase
	if err := r.db.Where("task_id = ?", req.TestTaskID).Find(&useCases).Omit("ctx_log", "response").Error; err != nil {
		c.JSON(404, r.createResponseWithErr(err))
		return
	}

	sort.Slice(useCases, func(i, j int) bool {
		return useCases[i].UpdatedAt.After(useCases[j].UpdatedAt)
	})

	c.JSON(200, r.createResponseWithPayload(useCases))
}

func (r *api) GetUseCase(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	if err := r.db.First(&useCase, "id = ?", req.UseCaseID).Error; err != nil {
		c.JSON(404, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(useCase))
}

func (r *api) modifyCaseRequest(c *gin.Context) {
	var useCase table2.UseCase
	err := c.ShouldBindJSON(&useCase)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	err = r.db.Model(&table2.UseCase{}).Where("id = ?", useCase.ID).Update("request", useCase.Request).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(useCase))
}

func (r *api) DeleteCase(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	err = r.db.Where("id = ?", req.UseCaseID).Delete(&table2.UseCase{}).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	c.JSON(204, r.createResponseWithPayload(nil))
}

func (r *api) UpdateUsecaseRule(c *gin.Context) {
	var req table2.UseCase
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := r.db.Model(&table2.UseCase{}).Where("id = ?", req.ID).Update("rule", req.Rule).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(req))
	return
}

const zagGraphRuntimeInfoUrl = "https://zag.pek01.in.zhihu.com/info/getGraphRuntimeInfo?appName=%s&unitName=%s&requestId=%s&writeTime=%d"

func (r *api) GetTimingDiagram(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.APPID == 0 || req.TestTaskID == "" || req.UseCaseID == "" {
		c.JSON(500, r.createResponseWithErr(fmt.Errorf("appID: %d, testTaskID: %s, useCaseID: %s is required", req.APPID, req.TestTaskID, req.UseCaseID)))
		return
	}

	var app table2.App
	err = r.db.First(&app, "id = ?", req.APPID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.First(&useCase, "id = ? AND task_id = ?", req.UseCaseID, req.TestTaskID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	requestID := fmt.Sprintf("%s_%d", req.UseCaseID, useCase.Version)
	logData, err := getGraphRuntimeInfoUrl(context.Background(), app.CloudName, requestID, useCase.UpdatedAt.UnixMilli())
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(logData.TimingInfo))
}

func (r *api) GetCtxLog(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.First(&useCase, "id = ?", req.UseCaseID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	if useCase.CtxLog == "" {
		c.JSON(200, r.createResponseWithPayload(nil))
		return
	}

	var ctxLog ctxlog.CtxLog
	err = json.Unmarshal([]byte(useCase.CtxLog), &ctxLog)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(ctxLog))
}

func (r *api) GetRunLog(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.APPID == 0 || req.TestTaskID == "" || req.UseCaseID == "" {
		c.JSON(500, r.createResponseWithErr(fmt.Errorf("appID: %d, testTaskID: %s, useCaseID: %s is required", req.APPID, req.TestTaskID, req.UseCaseID)))
		return
	}

	var app table2.App
	err = r.db.First(&app, "id = ?", req.APPID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.First(&useCase, "id = ? AND task_id = ?", req.UseCaseID, req.TestTaskID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	requestID := fmt.Sprintf("%s_%d", req.UseCaseID, useCase.Version)
	logData, err := getGraphRuntimeInfoUrl(context.Background(), app.CloudName, requestID, useCase.UpdatedAt.UnixMilli())
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	logDetails := make([]*LogDetail, 0, len(logData.LogMap.Biz))
	for _, biz := range logData.LogMap.Biz {
		if logDetail := ParseLogLine(c.Request.Context(), biz); logDetail != nil {
			logDetails = append(logDetails, logDetail)
		}
	}
	c.JSON(200, r.createResponseWithPayload(logDetails))
}

func (r *api) GetRunImg(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.APPID == 0 || req.TestTaskID == "" || req.UseCaseID == "" {
		c.JSON(500, r.createResponseWithErr(fmt.Errorf("appID: %d, testTaskID: %s, useCaseID: %s is required", req.APPID, req.TestTaskID, req.UseCaseID)))
		return
	}

	var app table2.App
	err = r.db.First(&app, "id = ?", req.APPID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.First(&useCase, "id = ? AND task_id = ?", req.UseCaseID, req.TestTaskID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	requestID := fmt.Sprintf("%s_%d", req.UseCaseID, useCase.Version)
	logData, err := getGraphRuntimeInfoUrl(context.Background(), app.CloudName, requestID, useCase.UpdatedAt.UnixMilli())
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(logData.RuntimeImgPath))
}

func mockBizLogDetails(ctx context.Context) ([]*LogDetail, error) {

	data, err := ioutil.ReadFile("./backend/api/mock_biz_log.json")
	if err != nil {
		return nil, err
	}

	var logMap LogMap

	err = json.Unmarshal(data, &logMap)
	if err != nil {
		return nil, err
	}

	logDetails := make([]*LogDetail, 0, len(logMap.Biz))
	for _, biz := range logMap.Biz {
		if logDetail := ParseLogLine(ctx, biz); logDetail != nil {
			logDetails = append(logDetails, logDetail)
		}
	}
	return logDetails, nil
}

func getGraphRuntimeInfoUrl(ctx context.Context, appName string, requestID string, runDate int64) (*LogData, error) {

	url := fmt.Sprintf(zagGraphRuntimeInfoUrl, appName, appName+"-test", requestID, runDate)

	resp, err := http.Get(url)
	if err != nil {
		log.Errorf(ctx, "请求失败: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Errorf(ctx, "读取响应失败: %v", err)
		return nil, err
	}

	var logData LogData
	err = json.Unmarshal(body, &logData)
	if err != nil {
		log.Errorf(ctx, "解析 JSON 失败: %v", err)
		return nil, err
	}

	return &logData, nil
}

func GenerateUsecaseByTemplateCase(templateCase *table2.TemplateCase, taskID string) *table2.UseCase {
	useCase := table2.UseCase{
		ID:        uuid.New().String(),
		CaseName:  uuid.New().String(),
		Request:   templateCase.Request,
		SourceID:  templateCase.ID,
		TaskID:    taskID,
		Condition: templateCase.ConditionName,
		Rule:      templateCase.Rule,
		Stable:    templateCase.Stable,
	}
	return &useCase
}

func (r *api) AddUsecaseToTask(c *gin.Context) {
	var req view.UseCaseBatchAddParam
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.UseCaseIDs) == 0 || req.TestTaskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UseCaseIDs and TestTaskID is required"})
		return
	}

	var poolCase []table2.TemplateCase
	for _, useCaseID := range req.UseCaseIDs {

		var templateCase table2.TemplateCase
		if err := r.db.Model(&table2.TemplateCase{}).Where("id = ?", useCaseID).First(&templateCase).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
			return
		}
		poolCase = append(poolCase, templateCase)
	}

	for _, templateCase := range poolCase {
		usecase := GenerateUsecaseByTemplateCase(&templateCase, req.TestTaskID)

		var existingUsecase table2.UseCase
		err := r.db.Model(&table2.UseCase{}).Where("task_id = ? AND case_name = ?", req.TestTaskID, templateCase.Name).First(&existingUsecase).Error
		if err == nil {
			usecase.CaseName = usecase.CaseName + uuid.NewString()
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {

			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check existing usecase: " + err.Error()})
			return
		}

		if err := r.db.Create(usecase).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create record: " + err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))
}

func validateUseCaseResponse(useCase *table2.UseCase) (bool, error) {
	if useCase.Rule == "" || useCase.Rule == "{}" {
		return true, nil
	}

	var rule map[string]interface{}
	err := json.Unmarshal([]byte(useCase.Rule), &rule)
	if err != nil {
		log.Errorf(context.Background(), "unmarshal rule fail, err: %v", err)
		return false, err
	}

	var response map[string]interface{}
	err = json.Unmarshal([]byte(useCase.Response), &response)
	if err != nil {
		log.Errorf(context.Background(), "unmarshal response fail, err: %v", err)
		return false, err
	}

	schemaLoader := gojsonschema.NewGoLoader(rule)
	documentLoader := gojsonschema.NewGoLoader(response)
	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		log.Errorf(context.Background(), "json schema validate fail, err: %v", err)
		return false, err
	}

	if !result.Valid() {
		log.Errorf(context.Background(), "response validation failed: %v", result.Errors())
		return false, nil
	}
	return true, nil
}

func ParseLogLine(ctx context.Context, logEntry *LogEntry) *LogDetail {
	logDetail := &LogDetail{
		LogWriteTime: logEntry.LogWriteTime,
		NodeName:     logEntry.NodeName,
	}

	parts := strings.Split(logEntry.LogStr, "|")
	if len(parts) != 4 {
		logDetail.Content = logEntry.LogStr
		return logDetail
	}

	logDetail.Type = strings.Trim(parts[0], "[]")
	logDetail.SessionID = strings.Trim(parts[1], "[]")
	logDetail.GraphName = strings.Trim(parts[2], "[]")

	lastPart := parts[3]
	logicNameEnd := strings.Index(lastPart, "]")
	if logicNameEnd == -1 {
		log.Error(ctx, "invalid log format: missing closing bracket")
	}

	logDetail.LogicName = strings.Trim(lastPart[:logicNameEnd+1], "[]")
	logDetail.Content = strings.TrimSpace(lastPart[logicNameEnd+1:])

	return logDetail
}
