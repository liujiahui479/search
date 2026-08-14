package api

import (
	"context"
	"errors"
	"fmt"
	backendgit "git.in.zhihu.com/ad-engine/tower/cmd/backend/git"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/cloud"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"gopkg.in/yaml.v2"
	"gorm.io/gorm"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
)

const configShadowBranchPrefix = "tower-auto-config/"

func configShadowBranch(templateID string) string {
	return configShadowBranchPrefix + templateID
}

func configSyncMRTitle(config table2.Config) string {
	return fmt.Sprintf("【配置自动同步】%s", config.Name)
}

func (r *api) configList(c *gin.Context) {
	query := view.QueryParam{}
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	var configs []table2.Config
	err = r.db.Where("app_id = ?", query.APPID).Find(&configs).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	sort.Slice(configs, func(i, j int) bool {
		if configs[i].Online {
			return true
		}
		if configs[j].Online {
			return false
		}
		return configs[i].UpdatedAt.After(configs[j].UpdatedAt)
	})

	var app table2.App
	err = r.db.First(&app, "id = ?", query.APPID).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	auth, err := checkAuth(getCurrentUser(c), app.CloudName)
	if err != nil {
		log.Errorf(context.Background(), "check auth failed: %v", err)
		c.JSON(200, r.createResponseWithPayload(&view.ConfigList{Configs: configs}))
		return
	}

	if !auth {
		c.JSON(200, r.createResponse(fmt.Sprintf(`https://cloud.in.zhihu.com/deploy/overview?all=true&name=%s`, app.CloudName), 400, "无权限"))
		return
	}

	c.JSON(200, r.createResponseWithPayload(&view.ConfigList{Configs: configs}))
}

func checkAuth(username string, appName string) (bool, error) {

	url := "https://cloud.in.zhihu.com/api/v1/apps/" + appName

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return true, err
	}
	request.Header.Set("sherman-api-key", os.Getenv("CLOUD_KEY"))
	response, err := http.DefaultClient.Do(request)

	defer response.Body.Close()
	var auth cloud.CloudAppAuth
	err = json.NewDecoder(response.Body).Decode(&auth)
	if err != nil {
		return true, err
	}

	found := false
	for _, userGroup := range auth.Members {
		if userGroup.RoleName == "Master" || userGroup.RoleName == "Developer" || userGroup.RoleName == "Owner" {
			for _, user := range userGroup.Users {
				if user.EmailPrefix == username {
					found = true
					break
				}
			}
		}
	}
	return found, nil
}

func (r *api) deleteConfig(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	err = r.db.Delete(&table2.Config{}, "id = ?", query.ConfigID).Error

	err = r.db.Delete(&table2.Logic{}, "config_id = ?", query.ConfigID).Error

	err = r.db.Delete(&table2.Service{}, "config_id = ?", query.ConfigID).Error

	err = r.db.Delete(&table2.Graph{}, "config_id = ?", query.ConfigID).Error
	c.JSON(200, r.createResponseWithPayload("success"))
}

func (r *api) createConfig(c *gin.Context) {
	var query view.QueryParam
	user := c.GetString("currentUser")

	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	var count int64
	err = r.db.Model(&table2.Config{}).Where("config_name = ? AND app_id = ?", query.Name, query.APPID).Count(&count).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	if count > 0 {
		c.JSON(409, r.createResponseWithCustomErr("配置名已存在:"+query.Name))
		return
	}

	var template table2.Template
	err = r.db.First(&template, "branch_name = ?", query.BranchName).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}
	if template.Ready != table2.TemplateStatusReady {
		c.JSON(503, r.createResponseWithCustomErr("模板未准备好"))
		return
	}

	config := &table2.Config{
		AppID:       query.APPID,
		Name:        query.Name,
		ClassBranch: query.BranchName,
		MRBranch:    query.BranchName,
		MRAddr:      query.BranchName,
		MRStatus:    table2.MRStatusGenerated,
		Author:      user,
	}

	err = r.db.Create(config).Error
	if err != nil {
		c.JSON(504, r.createResponseWithErr(err))
		return
	}

	shadowBranch := template.ShadowBranch
	if shadowBranch == "" {
		shadowBranch = configShadowBranch(template.ID)
	}
	if err = r.gitClient.CreateBranch(shadowBranch, template.BranchName); err != nil {
		r.db.Delete(config)
		c.JSON(505, r.createResponseWithErr(err))
		return
	}
	shadowCommit, err := r.gitClient.GetBranchHead(shadowBranch)
	if err != nil {
		r.db.Delete(config)
		c.JSON(505, r.createResponseWithErr(err))
		return
	}
	if err = r.db.Model(&table2.Template{}).Where("id = ?", template.ID).Updates(map[string]any{
		"shadow_branch":    shadowBranch,
		"shadow_commit_id": shadowCommit,
	}).Error; err != nil {
		r.db.Delete(config)
		c.JSON(505, r.createResponseWithErr(err))
		return
	}

	err = r.initConfig(*config)
	if err != nil {
		c.JSON(504, r.createResponseWithErr(err))
		return
	}

	err = r.createTestTask(config.ID)
	if err != nil {
		c.JSON(504, r.createResponseWithErr(fmt.Errorf("create test task failed: %v", err)))
	}

	c.JSON(200, r.createResponseWithPayload(&view.Response{Payload: config}))
}

func (r *api) pushConfig(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	var config table2.Config
	err = r.db.First(&config, "id = ?", query.ConfigID).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	var app *table2.App
	err = r.db.First(&app, "id = ?", config.AppID).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}

	var graphs []*table2.Graph
	err = r.db.Model(&table2.Graph{}).Find(&graphs, "config_id = ?", config.ID).Error
	if err != nil {
		c.JSON(502, r.createResponseWithCustomErr("Graph not exists"))
		return
	}

	var logics table2.Logics
	err = r.db.Find(&logics, "config_id = ?", query.ConfigID).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}

	var strategies table2.Strategies
	err = r.db.Find(&strategies, "config_id = ?", query.ConfigID).Error
	if err != nil {
		c.JSON(504, r.createResponseWithErr(err))
		return
	}

	var resources table2.Resources
	err = r.db.Find(&resources, "config_id = ?", query.ConfigID).Order("resource_name").Error
	if err != nil {
		c.JSON(506, r.createResponseWithErr(err))
		return
	}
	var service *table2.Service
	err = r.db.First(&service, "config_id = ?", query.ConfigID).Error
	if err != nil {
		c.JSON(508, r.createResponseWithErr(err))
		return
	}

	exists := r.gitClient.BranchExists(config.ClassBranch)
	if !exists {
		c.JSON(513, r.createResponseWithErr(fmt.Errorf("branch %s does not exist", config.ClassBranch)))
		return
	}
	var template table2.Template
	if err = r.db.First(&template, "branch_name = ?", config.ClassBranch).Error; err != nil {
		c.JSON(513, r.createResponseWithErr(err))
		return
	}
	shadowBranch, err := r.lazyEnsureTemplateShadowBranch(&template)
	if err != nil {
		c.JSON(513, r.createResponseWithErr(err))
		return
	}
	if !r.gitClient.BranchExists(shadowBranch) {
		c.JSON(513, r.createResponseWithErr(fmt.Errorf("shadow branch %s does not exist", shadowBranch)))
		return
	}

	if err = r.commitGeneratedConfigFiles(shadowBranch, app.Name, service, graphs, resources, logics, strategies); err != nil {
		c.JSON(509, r.createResponseWithErr(err))
		return
	}
	shadowCommit, err := r.gitClient.GetBranchHead(shadowBranch)
	if err != nil {
		c.JSON(510, r.createResponseWithErr(err))
		return
	}
	_, err = r.gitClient.MergeShadowBranch(shadowBranch, config.ClassBranch, configSyncMRTitle(config), shadowCommit)
	var shadowConflict int
	var nochange bool
	switch {
	case err == nil:
	case errors.Is(err, backendgit.ErrMergeRequestConflict):
		shadowConflict = 1
	case errors.Is(err, backendgit.ErrMergeRequestNoChanges):
		nochange = true
	default:
		c.JSON(510, r.createResponseWithErr(err))
		return
	}
	if err = r.updateTemplateShadowState(template.ID, shadowCommit, shadowConflict); err != nil {
		c.JSON(512, r.createResponseWithErr(err))
		return
	}

	result := view.ConfigPushResult{Conflict: shadowConflict == 1, Nochange: nochange, CommitID: shadowCommit, Commands: buildConfigConflictCommands(config.ClassBranch, shadowCommit)}
	c.JSON(http.StatusOK, r.createResponse(result, http.StatusOK, ""))
}

func (r *api) commitGeneratedConfigFiles(shadowBranch, appName string, service *table2.Service, graphs []*table2.Graph, resources table2.Resources, logics table2.Logics, strategies table2.Strategies) error {
	return errors.Join(
		r.commitRemoteServiceConfigFile(shadowBranch, service, graphs, resources, appName),
		r.commitRemoteGraphFile(graphs, logics, strategies, shadowBranch, appName),
		r.commitRemoteRegisterCode(appName, logics, resources, service, shadowBranch),
	)
}

func (r *api) updateTemplateShadowState(templateID, shadowCommit string, shadowConflict int) error {
	return r.db.Model(&table2.Template{}).Where("id = ?", templateID).Updates(map[string]any{
		"shadow_conflict":  shadowConflict,
		"shadow_commit_id": shadowCommit,
	}).Error
}

func (r *api) lazyEnsureTemplateShadowBranch(template *table2.Template) (string, error) {
	if template.ShadowBranch != "" {
		return template.ShadowBranch, nil
	}

	shadowBranch := configShadowBranch(template.ID)
	if err := r.gitClient.CreateBranch(shadowBranch, template.BranchName); err != nil {
		return "", err
	}
	shadowCommit, err := r.gitClient.GetBranchHead(shadowBranch)
	if err != nil {
		return "", err
	}
	if err = r.db.Model(&table2.Template{}).Where("id = ?", template.ID).Updates(map[string]any{
		"shadow_branch":    shadowBranch,
		"shadow_commit_id": shadowCommit,
	}).Error; err != nil {
		return "", err
	}

	return shadowBranch, nil
}

func buildConfigConflictCommands(businessBranch, shadowCommit string) []string {
	return []string{
		"git fetch origin",
		"git switch " + shellQuote(businessBranch),
		"git pull --ff-only origin " + shellQuote(businessBranch),
		"git merge --no-ff " + shellQuote(shadowCommit),
		"git push origin " + shellQuote(businessBranch),
	}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func (r *api) getMRAddr(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	var config table2.Config
	err = r.db.First(&config, "id = ?", query.ConfigID).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	var app table2.App
	err = r.db.First(&app, "id = ?", config.AppID).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}
	open := true
	if config.MRStatus == table2.MRStatusMerged {
		open = false
	}

	mrid, err := r.gitClient.GetMRID(config.MRAddr, open)
	if err != nil && config.MRStatus == table2.MRStatusGenerated {
		title := url.QueryEscape(fmt.Sprintf(`【%s】%s`, app.Name, config.Name))
		baseUrL := fmt.Sprintf(`https://one.in.zhihu.com/new-one/repos/ad-engine/tower/merge_requests/new?sourceBranch=%s&sourceRepoId=61183&sourceRepoName=ad-engine%%2Ftower&step=two&targetBranch=master&targetRepoId=61183&targetRepoName=ad-engine%%2Ftower&title=%s`, config.MRBranch, title)
		c.JSON(201, r.createResponseWithMsgCode(300, baseUrL))
		return
	}
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}
	err = r.db.Model(&config).Updates(&config).Error
	if err != nil {
		c.JSON(504, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(fmt.Sprintf(`https://one.in.zhihu.com/repos/ad-engine/tower/merge_requests/%v`, mrid)))
}

func (r *api) resetConfig(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 || req.APPID == 0 {
		c.JSON(500, r.createResponseWithCustomErr("config id and name are required"))
		return
	}

	var config table2.Config
	err = r.db.Model(&table2.Config{}).First(&config, "id = ?", req.ConfigID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(fmt.Errorf("config fetch err %v", err)))
	}

	var template table2.Template
	err = r.db.First(&template, "branch_name = ?", config.ClassBranch).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(fmt.Errorf("template fetch err %v", err)))
	}

	err = r.initConfig(config)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createDefaultResponse())
}

func (r *api) initConfig(config table2.Config) error {
	if config.ID == 0 {
		return errors.New("config id is required")
	}
	var app table2.App
	err := r.db.First(&app, "id = ?", config.AppID).Error
	if err != nil {
		return fmt.Errorf("app fetch err %v", err)
	}

	servicePath := fmt.Sprintf("auto_config/%s/service/service.yaml", app.Name)
	file, err := r.gitClient.DownloadFile(config.MRBranch, servicePath)
	if err != nil {
		return fmt.Errorf("download service file err: %v", err)
	}
	serviceOption := &service.Option{}
	err = yaml.Unmarshal(file, serviceOption)
	if err != nil {
		return err
	}

	err = r.initService(config, serviceOption)
	if err != nil {
		return fmt.Errorf("init service: %w", err)
	}
	err = r.initResource(config, serviceOption)
	if err != nil {
		return fmt.Errorf("init resource: %w", err)
	}

	err = r.initGraph(config, serviceOption)
	if err != nil {
		return fmt.Errorf("init graph: %w", err)
	}
	return nil
}

func (r *api) testOnline(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}
	var config table2.Config
	err = r.db.First(&config, "id = ? AND app_id = ?", req.ConfigID, req.APPID).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	var oldConfig table2.Config
	err = r.db.First(&oldConfig, "online = ? AND app_id = ?", true, req.APPID).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {
		err = tx.Model(&oldConfig).Update("online", false).Error
		if err != nil {
			return err
		}

		err = tx.Model(&config).Update("mr_status", table2.MRStatusMerged).Error
		if err != nil {
			return err
		}
		err = tx.Model(&config).Update("online", true).Error
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createDefaultResponse())
}
