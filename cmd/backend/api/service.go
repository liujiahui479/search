package api

import (
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"gopkg.in/yaml.v2"

	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultGfLink = "https://gf.in.zhihu.com/d/71Pc1szIz/zag-framework-gong-gong-jian-kong?orgId=1&from=now-1h&to=now&var-AppName=zplus-engine&var-ServiceName=All&var-BizNodeType=All&var-Pxx=percentile.99"

func (r *api) updateServiceInfo(c *gin.Context) {
	var req view.Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}
	err = r.db.Omit("id").Where("config_id = ?", req.ConfigID).Model(&req.Service).Updates(&req.Service).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return

	}
	c.JSON(200, r.createDefaultResponse())
}

func (r *api) getServiceInfo(c *gin.Context) {
	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var serviceDB table2.Service
	err = r.db.First(&serviceDB, "config_id = ?", req.ConfigID).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(serviceDB))
}

func (r *api) initService(config table2.Config, serviceOption *service.Option) error {

	serviceDB := &table2.Service{
		Name:                 serviceOption.Name,
		ConfigID:             config.ID,
		TargetName:           serviceOption.Service.Target,
		GrpcPort:             int(serviceOption.Service.Port.Grpc),
		ThriftPort:           int(serviceOption.Service.Port.Thrift),
		HTTPPort:             int(serviceOption.Service.Port.HTTP),
		PprofPort:            int(serviceOption.Service.Port.Pprof),
		LogLevel:             int(serviceOption.LogLevel),
		ServiceDiscoveryName: serviceOption.Service.Name,
		Class:                serviceOption.Driver,
		Sentry:               serviceOption.Service.SentryPath,
	}

	err := r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Delete(&table2.Service{}, "config_id = ?", config.ID).Error
		if err != nil {
			return err
		}
		err = tx.Clauses(clause.OnConflict{
			DoUpdates: clause.AssignmentColumns([]string{"config_id", "service_name", "target_name", "service_discovery_name", "service_description", "sentry", "thrift_port", "grpc_port", "http_port", "log_level", "gf_link", "pprof_port", "class"}),
		}).Create(serviceDB).Error
		return err
	})
	if err != nil {
		return err
	}

	return err
}

func (r *api) createService(c *gin.Context) {
	var req view.Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	req.Service.GFLink = defaultGfLink
	err = r.db.Omit("id").Model(&req.Service).Create(&req.Service).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return

	}
	c.JSON(200, r.createDefaultResponse())
}

func (r *api) commitRemoteServiceConfigFile(newBranch string, service *table2.Service, graphs []*table2.Graph, resources table2.Resources, appName string) error {
	baseDir := "auto_config/" + appName + "/service"
	err := r.gitClient.DeleteFullDir(newBranch, baseDir)
	if err != nil {
		return err
	}
	configFile, err := service.GenerateServiceConfigFile(graphs, appName)
	if err != nil {
		return err
	}

	yamlResource, err := resources.GenerateResourceConfigFile()
	if err != nil {
		return err
	}
	configFile.Resource = *yamlResource

	yamlData, err := yaml.Marshal(configFile)
	if err != nil {
		return err
	}
	err = r.gitClient.CreateFile(baseDir, "service.yaml", string(yamlData), newBranch, "add service config file")
	if err != nil {
		return err
	}
	return nil
}
