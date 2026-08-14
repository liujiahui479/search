package api

import (
	"context"
	"encoding/json"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"net/http"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/gin-gonic/gin"
)

type ConditionResponse struct {
	IsSuccess bool            `json:"is_success"`
	Data      []ConditionData `json:"data"`
}

type ConditionData struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Content any    `json:"content"`
}

func GetAllCondition(appName string, unitName string, appID int64) ([]table2.Condition, error) {
	queryAppName := appName
	queryUnitName := unitName
	if appName == "zplus-tower" {
		queryAppName = "zplus-engine"
	}

	url := fmt.Sprintf("https://xgr.in.zhihu.com/api/record/config/getRecordConfigByApp?app_name=%s&unit_name=%s&creator=tower", queryAppName, queryUnitName)

	fmt.Println(url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	var response ConditionResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, err
	}

	if !response.IsSuccess {
		log.Errorf(context.Background(), "get condition err")
	}

	var conditions []table2.Condition

	for _, condition := range response.Data {

		conditionName := strings.Split(condition.Name, "_")
		if len(conditionName) < 3 {
			log.Errorf(context.Background(), "conditionName is not valid: %s", condition.Name)
			continue
		}
		version := conditionName[len(conditionName)-1]
		conditionName = conditionName[1 : len(conditionName)-1]
		newName := strings.Join(conditionName, "_")

		conditions = append(conditions, table2.Condition{
			SourceName: condition.Name,
			SourceID:   int64(condition.ID),
			AppName:    appName,
			Name:       newName,
			AppID:      appID,
			Version:    version,
		})
	}
	return conditions, nil
}
func (r *api) refreshConditions(c *gin.Context) {
	err := r.updateConditions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Conditions refreshed successfully"})
}

func (r *api) updateConditions() error {
	var apps []table2.App
	err := r.db.Find(&apps).Error
	if err != nil {
		return err
	}

	for _, app := range apps {
		var originalConditions []*table2.Condition
		err := r.db.Where("app_id = ?", app.ID).Find(&originalConditions).Error
		if err != nil {
			return err
		}
		var originalConditionSet = make(map[string]bool)
		for _, c := range originalConditions {
			originalConditionSet[c.Name+c.Version] = true
		}

		conditions, err := GetAllCondition(app.CloudName, app.UnitName, app.ID)
		if err != nil {
			return err
		}

		for _, c := range conditions {
			if originalConditionSet[c.Name+c.Version] {
				continue
			}
			err := r.db.Create(&c).Error
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *api) GetAllConditions(c *gin.Context) {

	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var conditions []table2.Condition
	var query = r.db.Model(&table2.Condition{})

	if req.APPID != 0 {
		query = query.Where("app_id = ?", req.APPID)
	}

	err = query.Find(&conditions).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(conditions))
}
