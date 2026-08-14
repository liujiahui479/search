package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"net/http"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *api) GetAllTemplateCase(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var query = r.db.Model(&table2.TemplateCase{}).Omit("request")

	if req.APPID != 0 {
		query = query.Where("app_id = ?", req.APPID)
	}
	if req.ConditionID != 0 {
		query = query.Where("condition_id = ?", req.ConditionID)
	}

	if req.Limit > 0 {
		query = query.Limit(req.Limit)
	}

	var templateCase []table2.TemplateCase

	if err := query.Find(&templateCase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(templateCase))
}

func (r *api) GetTemplateCaseDetail(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.UseCaseID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UseCaseID is required"})
		return
	}

	query := r.db.Model(&table2.TemplateCase{}).Where("id = ?", req.UseCaseID)
	var useCasePool table2.TemplateCase
	if err := query.First(&useCasePool).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(useCasePool))
}

func (r *api) UpdateTemplateCase(c *gin.Context) {
	var templateCase table2.TemplateCase
	if err := c.ShouldBindJSON(&templateCase); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := r.db.Model(&table2.TemplateCase{}).Where("id = ?", templateCase.ID).Updates(map[string]interface{}{
		"name":        templateCase.Name,
		"description": templateCase.Description,
		"request":     templateCase.Request,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update record: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))
}

func (r *api) DeleteTemplateCase(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}

	for _, useCaseID := range req.UseCaseIDs {
		if err := r.db.Model(&table2.TemplateCase{}).Where("id = ?", useCaseID).Delete(&table2.TemplateCase{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete record: " + err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))
}

func (r *api) AddTemplateCase(c *gin.Context) {
	var apps []table2.App

	if err := r.db.Model(&table2.App{}).Find(&apps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	var conditions []table2.Condition
	if err := r.db.Model(&table2.Condition{}).Find(&conditions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	var cases []table2.TemplateCase
	for _, condition := range conditions {
		temCases, err := GetAllCasesByCondition(condition.ID, condition.Name, condition.AppID, condition.AppName, condition.SourceID)
		if err != nil {
			log.Errorf(c, "Failed to get cases: %v", err)
			continue
		}
		cases = append(cases, temCases...)
	}

	if err := r.db.Model(&table2.TemplateCase{}).Where("stable = 0").Delete(&table2.TemplateCase{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete record: " + err.Error()})
		return
	}

	if err := r.db.CreateInBatches(cases, 20).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create record: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))

}

type templateCaseResponse struct {
	Code string     `json:"code"`
	Msg  string     `json:"msg"`
	Data []CaseData `json:"data"`
}

type CaseData struct {
	DataId     int64  `json:"data_id"`
	RecordData string `json:"record_data"`
	Convert    bool   `json:"convert"`
}

func GetAllCasesByCondition(conditionID int64, conditionName string, appID int64, appName string, sourceID int64) ([]table2.TemplateCase, error) {
	url := fmt.Sprintf("https://xgr.in.zhihu.com/api/record/data/getLatestRecordDataByConfig?config_id=%d", sourceID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	var templateCaseResponse templateCaseResponse
	err = json.NewDecoder(resp.Body).Decode(&templateCaseResponse)
	if err != nil {
		return nil, err
	}

	if templateCaseResponse.Code == "-200" {
		return nil, fmt.Errorf("failed to get cases: %s", templateCaseResponse.Msg)
	}

	var cases []table2.TemplateCase
	for _, caseData := range templateCaseResponse.Data {
		bytes, err := base64.StdEncoding.DecodeString(caseData.RecordData)
		if err != nil {
			return nil, err
		}
		cases = append(cases, table2.TemplateCase{
			ID:            uuid.New().String(),
			ConditionID:   conditionID,
			ConditionName: conditionName,
			Request:       string(bytes),
			Name:          fmt.Sprintf("Case-%s", uuid.New().String()[:8]),
			AppID:         appID,
			Description:   "",
			AppName:       appName,
		})
	}

	return cases, nil
}

func (r *api) StableTemplateCase(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var usecase table2.UseCase
	if err := r.db.Model(&table2.UseCase{}).Where("id = ?", req.UseCaseID).First(&usecase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	var templateCase table2.TemplateCase
	if err := r.db.Model(&table2.TemplateCase{}).Where("id = ?", usecase.SourceID).First(&templateCase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	copyTemplateCase := copyTemplateCase(templateCase)
	copyTemplateCase.Stable = 1
	copyTemplateCase.Name = fmt.Sprintf("%s-stable", templateCase.Name)

	if err := r.db.Create(&copyTemplateCase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create record: " + err.Error()})
		return
	}

	if err := r.db.Model(&table2.UseCase{}).Where("id = ?", usecase.ID).Update("stable", 1).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update record: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))
}

func (r *api) UnstableTemplateCase(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var usecase table2.UseCase
	if err := r.db.Model(&table2.UseCase{}).Where("id = ?", req.UseCaseID).First(&usecase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch record: " + err.Error()})
		return
	}

	if err := r.db.Model(&table2.TemplateCase{}).Where("id = ?", usecase.SourceID).Update("stable", 0).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update record: " + err.Error()})
		return
	}

	if err := r.db.Model(&table2.UseCase{}).Where("id = ?", usecase.ID).Update("stable", 0).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update record: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(nil))
}

func copyTemplateCase(templateCase table2.TemplateCase) table2.TemplateCase {
	return table2.TemplateCase{
		ID:            uuid.New().String(),
		ConditionID:   templateCase.ConditionID,
		ConditionName: templateCase.ConditionName,
		Request:       templateCase.Request,
		Name:          templateCase.Name,
		AppID:         templateCase.AppID,
		Description:   templateCase.Description,
		AppName:       templateCase.AppName,
		Rule:          templateCase.Rule,
		Author:        templateCase.Author,
		Stable:        0,
	}
}
