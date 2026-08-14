package api

import (
	"context"
	"fmt"
	"os"
	"sync"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/git"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/testclient"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

type api struct {
	db         *gorm.DB
	devEnv     bool
	gitClient  *git.Client
	testClient *testclient.TestClient
	taskStore  sync.Map
	lock       sync.Mutex
}

type TaskCtx struct {
	TestTaskID string
	Version    int64
	cancel     context.CancelFunc
}

func newAPI(db *gorm.DB, towerClient *git.Client) *api {
	return &api{
		devEnv:     !(os.Getenv("ZAE_ENV") == "production"),
		db:         db,
		gitClient:  towerClient,
		testClient: testclient.NewTestClient(),
	}
}

func Route(e *gin.Engine, db *gorm.DB, towerClient *git.Client) {
	api := newAPI(db, towerClient)
	e.GET("/check_health", checkHealth)
	loginAPI := e.Group("/user")
	{
		loginAPI.GET("/login", api.login)
		loginAPI.GET("/oAuth", api.oAuth)
		loginAPI.GET("/get", api.getUser)
	}
	baseRoute := e.Group("/api")
	baseRoute.Use(api.mustLogin)

	appAPI := baseRoute.Group("/app")
	{
		appAPI.GET("/list", api.appList)
		appAPI.POST("/create", api.createAPP)
	}

	cloudAPI := baseRoute.Group("/cloud")
	{
		cloudAPI.GET("/cloud_apps", api.cloudApps)
		cloudAPI.GET("/cloud_resources", api.cloudResources)
		cloudAPI.GET("/cloud_sandboxs", api.sandboxList)
	}

	serviceAPI := baseRoute.Group("/service")
	{
		serviceAPI.POST("/update", api.updateServiceInfo)
		serviceAPI.POST("/create", api.createService)
		serviceAPI.GET("", api.getServiceInfo)
	}

	configAPI := baseRoute.Group("/config")
	{
		configAPI.GET("/reset", api.resetConfig)
		configAPI.GET("/list", api.configList)
		configAPI.GET("/create", api.createConfig)
		configAPI.GET("/delete", api.deleteConfig)
		configAPI.GET("/push", api.pushConfig)
		configAPI.GET("/mr_addr", api.getMRAddr)
		configAPI.GET("/test_online", api.testOnline)

	}

	graphAPI := baseRoute.Group("/graph")
	{
		graphAPI.POST("/update", api.updateGraph)
		graphAPI.POST("/create", api.createGraph)
		graphAPI.GET("/info", api.getGraph)
		graphAPI.GET("/all", api.getAllGraphs)
		graphAPI.GET("/businessNames", api.getBusinessNames)
		graphAPI.POST("/add_groups", api.addGroups)
		graphAPI.GET("/group", api.getGraphByGroup)
		graphAPI.GET("/groups", api.getAllGroups)
		graphAPI.POST("/update_group", api.updateGraphByGroup)
		graphAPI.POST("/update_groups", api.updateGroups)
	}

	classAPI := baseRoute.Group("/class")
	{
		classAPI.GET("/templates", api.classList)
		classAPI.GET("/list", api.classByType)
		classAPI.GET("", api.classByName)
	}

	resourceAPI := baseRoute.Group("/resource")
	{
		resourceAPI.POST("/create", api.createResourceInfo)
		resourceAPI.DELETE("/delete", api.deleteResourceInfo)
		resourceAPI.POST("/update", api.updateResourceInfo)
		resourceAPI.GET("/list", api.readResourceInfo)
		resourceAPI.GET("/get", api.getResourceByName)
		resourceAPI.GET("/depend", api.getDependency)
		resourceAPI.GET("/topology", api.getResourceTopology)
	}

	logicAPI := baseRoute.Group("/logic")
	{
		logicAPI.GET("/list", api.readLogics)
		logicAPI.GET("/get", api.readLogic)
		logicAPI.POST("/update", api.updateLogic)
		logicAPI.POST("/create", api.createLogic)
		logicAPI.POST("/delete", api.deleteLogic)
	}

	enumAPI := baseRoute.Group("/enum")
	{
		enumAPI.GET("", api.enumLogic)
	}

	recordAPI := baseRoute.Group("/record")
	{
		recordAPI.GET("", api.getRecord)
	}

	webhookRoute := e.Group("/api/webhook")
	{
		webhookRoute.POST("/scan", api.scanClassAPI)
		webhookRoute.POST("/check_comment", api.checkLogicComment)

	}

	strategyAPI := baseRoute.Group("/strategy")
	{
		strategyAPI.GET("/list", api.getStrategyList)
		strategyAPI.GET("/offline", api.offlineStrategy)
		strategyAPI.GET("/push", api.pushStrategy)
		strategyAPI.POST("/create", api.createStrategy)
		strategyAPI.GET("/delete", api.deleteStrategy)
		strategyAPI.GET("/add_exp_group", api.addExpGroup)
		strategyAPI.GET("/add_exp_logic", api.addExpLogic)
		strategyAPI.GET("/delete_exp_logic", api.deleteExpLogic)
		strategyAPI.GET("/get_exp_base_list", api.getExpBaseList)
		strategyAPI.GET("/add_exp_base", api.addExpBase)
		strategyAPI.GET("/get_exp_group_list", api.getExpGroupList)
		strategyAPI.GET("/get_exp_logic_list", api.getExpLogicList)
	}

	automationRoute := e.Group("/api/automation")
	{
		automationRoute.GET("/testTask", api.GetTestTask)
		automationRoute.GET("/testTask/serviceLog", api.GetServiceLog)
		automationRoute.GET("/testTask/useCases", api.GetUseCaseList)
		automationRoute.GET("/testTask/useCasesSimpleList", api.GetSimpleUseCaseList)
		automationRoute.GET("/testTask/execute", api.executeTask)
		automationRoute.GET("/testTask/cancel", api.TerminateTask)

		automationRoute.GET("/testTask/ctxmeta", api.getCtxMeta)

		automationRoute.GET("/testTask/ctxmeta/collected", api.getCollectedCtxMeta)
		automationRoute.POST("/testTask/ctxmeta/collected/update/fields", api.updateCollectedFeilds)
		automationRoute.POST("/testTask/ctxmeta/collected/update/logics", api.updateCollectedLogic)

		automationRoute.GET("/useCase", api.GetUseCase)
		automationRoute.GET("/useCase/timingDiagram", api.GetTimingDiagram)
		automationRoute.GET("/useCase/runLog", api.GetRunLog)
		automationRoute.GET("/useCase/runImg", api.GetRunImg)
		automationRoute.POST("/useCase/modifyRequest", api.modifyCaseRequest)
		automationRoute.POST("/useCase/modifyRule", api.UpdateUsecaseRule)
		automationRoute.GET("/useCase/ctxLog", api.GetCtxLog)
		automationRoute.GET("/useCase/delete", api.DeleteCase)

		automationRoute.GET("/useCase/ctxLog/list", api.getLogicCtxLogListByCaseID)
		automationRoute.GET("/useCase/ctxLog/logic", api.getLogicCtxLogByCaseID)

		automationRoute.GET("/condition/addAll", api.refreshConditions)
		automationRoute.GET("/condition/getAll", api.GetAllConditions)
		automationRoute.GET("/templateCase/refresh", api.AddTemplateCase)

		automationRoute.GET("/templateCase/delete", api.DeleteTemplateCase)
		automationRoute.GET("/templateCase/getAll", api.GetAllTemplateCase)
		automationRoute.GET("/templateCase/getByID", api.GetTemplateCaseDetail)
		automationRoute.POST("/templateCase/update", api.UpdateTemplateCase)
		automationRoute.GET("/templateCase/stable", api.StableTemplateCase)
		automationRoute.GET("/templateCase/unstable", api.UnstableTemplateCase)

		automationRoute.POST("/useCase/add", api.AddUsecaseToTask)
	}

}

func (r *api) createResponseWithErr(err error) view.Response {
	return view.Response{
		Msg: view.BizError{
			Code: 500,
			Msg:  err.Error(),
		},
	}
}

func (r *api) createResponseWithCustomErr(msg string) view.Response {
	return view.Response{
		Msg: view.BizError{
			Code: 500,
			Msg:  msg,
		},
	}
}

func (r *api) createResponseWithMsgErr(msg string, err error) view.Response {
	return view.Response{
		Msg: view.BizError{
			Code: 500,
			Msg:  fmt.Sprintf("%v:%v", msg, err),
		},
	}
}

func (r *api) createResponse(payload any, code int, msg string) view.Response {
	return view.Response{
		Payload: payload,
		Msg: view.BizError{
			Code: code,
			Msg:  msg,
		},
	}
}

func (r *api) createDefaultResponse() view.Response {
	return view.Response{
		Msg: view.BizError{
			Code: 200,
		},
	}
}

func (r *api) createResponseWithPayload(payload any) view.Response {
	return view.Response{
		Payload: payload,
		Msg: view.BizError{
			Code: 200,
		},
	}
}

func (r *api) createResponseWithMsgCode(code int, payload any) view.Response {
	return view.Response{
		Payload: payload,
		Msg: view.BizError{
			Code: code,
		},
	}
}

func checkHealth(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "ok",
	})
}
