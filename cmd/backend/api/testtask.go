package api

import (
	"context"
	"encoding/json"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"io"
	"net/http"
	"strconv"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/durationpb"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (r *api) GetServiceLog(c *gin.Context) {
	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.TestTaskID == "" {
		c.JSON(503, r.createResponseWithCustomErr("test task id is required"))
		return
	}

	var testTask table2.TestTask
	err = r.db.Where("id = ?", req.TestTaskID).Find(&testTask).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get test task fail, err: %v", err)))
		return
	}

	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	defer ws.Close()

	var logs []table2.Log
	err = r.db.Model(&table2.Log{}).Where("task_id = ? AND version = ?", testTask.ID, testTask.Version).Find(&logs).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get task log fail, err: %v", err)))
		return
	}

	content, idx := r.logs2string(logs)
	ws.WriteMessage(websocket.TextMessage, []byte(content))

	var index int64 = idx

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	var waitCount int = 0

	for {
		select {
		case <-ticker.C:
			if waitCount >= 10 {

				endMsg := fmt.Sprintf("testTask: %s log send connect end !!!", req.TestTaskID)
				if err := ws.WriteMessage(websocket.TextMessage, []byte(endMsg)); err != nil {
					c.JSON(500, r.createResponseWithErr(err))
					return
				}
				c.JSON(200, r.createResponseWithPayload("success"))
				return
			}

			err = r.db.Model(&table2.Log{}).Where("task_id = ? AND version = ? AND log_index > ?", testTask.ID, testTask.Version, index).Find(&logs).Error
			if err != nil {
				log.Errorf(context.Background(), "get task log fail, err: %v", err)
				continue
			}

			var task table2.TestTask
			err = r.db.Where("id = ?", testTask.ID).Find(&task).Error
			if err != nil {
				log.Errorf(context.Background(), "get test task fail, err: %v\n", err)
				c.JSON(500, r.createResponseWithErr(err))
				return
			}
			if task.State == table2.TaskStatus_Init {
				c.JSON(200, r.createResponseWithPayload("新建任务，暂未执行"))
				return
			}
			if task.State == table2.TaskStatus_Finished || task.State < 0 {
				log.Infof(context.Background(), "task state: %v\n", task.State)
				waitCount++
			}

			if len(logs) == 0 {
				continue
			}

			content, idx = r.logs2string(logs)

			if err := ws.WriteMessage(websocket.TextMessage, []byte(content)); err != nil {
				c.JSON(500, r.createResponseWithErr(err))
				return
			}
			index = idx
		}
	}
}

func (r *api) logs2string(logs []table2.Log) (string, int64) {

	var maxIndex int64
	var content string
	for _, l := range logs {
		if l.Index > maxIndex {
			maxIndex = l.Index
		}
		content += l.Content + "\n"
	}
	return content, maxIndex
}

func (r *api) createTestTask(configID int64) error {

	testTaskID := uuid.New().String()

	var config table2.Config
	err := r.db.Where("id = ?", configID).Find(&config).Error
	if err != nil || config.ID == 0 {
		return fmt.Errorf("config id %v not exists", configID)
	}

	var app table2.App
	err = r.db.Where("id = ?", config.AppID).Find(&app).Error
	if err != nil {
		return fmt.Errorf("app fetch ID %v, err: %v", config.AppID, err)
	}

	var testTask table2.TestTask
	err = r.db.Where("config_id = ?", configID).Find(&testTask).Error
	if err != nil {
		return fmt.Errorf("test task find fail, err: %v", err)
	}

	var templateUsecase []*table2.TemplateCase
	err = r.db.Model(&table2.TemplateCase{}).Where("app_id = ? AND stable = 1", app.ID).Find(&templateUsecase).Error
	if err != nil {
		return fmt.Errorf("template case find fail, err: %v", err)
	}

	for _, usecase := range templateUsecase {
		usecase := GenerateUsecaseByTemplateCase(usecase, testTaskID)
		if err := r.db.Create(usecase).Error; err != nil {
			return fmt.Errorf("create test case fail, err: %v", err)
		}
	}

	testTask.ID = testTaskID
	testTask.TaskName = "task-" + testTaskID
	testTask.ConfigID = config.ID
	testTask.Version = 0
	testTask.State = table2.TaskStatus_Init
	err = r.db.Create(&testTask).Error
	if err != nil {
		return fmt.Errorf("create test task fail, err: %v", err)
	}
	return nil
}

func (r *api) processCaseResult(caseResult *proto.CaseResult) {
	var status table2.CaseStatus
	switch caseResult.Status {
	case proto.CaseStatus_PENDING:
		status = table2.CaseStatus_Pending
	case proto.CaseStatus_FAILED:
		status = table2.CaseStatus_Failed
	case proto.CaseStatus_PASSED:
		status = table2.CaseStatus_Success
	case proto.CaseStatus_RUNNING:
		status = table2.CaseStatus_Running
	default:
		status = table2.CaseStatus_NotExecuted
	}
	r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("state", status)

	if status == table2.CaseStatus_Success || status == table2.CaseStatus_Failed {

		r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("response", caseResult.Response)
		r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("ctx_log", caseResult.CtxLog)
		r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("duration", DurationToMillisecondsString(caseResult.Duration))
	}

	if status == table2.CaseStatus_Success {
		var useCase table2.UseCase
		err := r.db.Where("id = ?", caseResult.CaseId).First(&useCase).Error
		if err != nil {
			log.Errorf(context.Background(), "get use case fail, err: %v", err)
			return
		}

		if useCase.Rule == "" {
			return
		}
		valid, err := validateUseCaseResponse(&useCase)
		if err != nil {
			log.Errorf(context.Background(), "validate use case fail, err: %v", err)
			return
		}
		if !valid {
			r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("state", table2.CaseStatus_Invalidated)
		}
		r.db.Model(&table2.UseCase{}).Where("id = ?", caseResult.CaseId).Update("state", table2.CaseStatus_Validated)
	}
}

func (r *api) executeTask(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	r.lock.Lock()
	defer r.lock.Unlock()

	if _, ok := r.taskStore.Load(req.TestTaskID); ok {
		c.JSON(500, r.createResponseWithCustomErr("task already exec"))
		return
	}

	var testTask table2.TestTask
	err = r.db.Where("id = ?", req.TestTaskID).Find(&testTask).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get test task fail, err: %v", err)))
		return
	}

	var config table2.Config
	err = r.db.Where("id = ?", testTask.ConfigID).Find(&config).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get config fail, err: %v", err)))
		return
	}

	var app table2.App
	err = r.db.Model(&app).Where("id = ?", config.AppID).Find(&app).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get app fail, err: %v", err)))
		return
	}

	var cases []*table2.UseCase
	err = r.db.Where("task_id = ?", testTask.ID).Find(&cases).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get cases fail, err: %v", err)))
		return
	}

	if req.UseCaseID != "" {
		useCase := table2.UseCase{}
		err = r.db.Where("id = ?", req.UseCaseID).First(&useCase).Error
		if err != nil {
			c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get use case fail, err: %v", err)))
			return
		}
		cases = []*table2.UseCase{&useCase}
	}

	if config.MRStatus == table2.MRStatusNotReady {
		c.JSON(500, r.createResponseWithCustomErr("MR未准备就绪，无法进行自动化测试"))
		return
	} else if config.MRStatus == table2.MRStatusMerged && config.ClassBranch != "master" {
		c.JSON(500, r.createResponseWithCustomErr("MR已合并(分支可能被回收), 无法进行自动化测试"))
		return
	}

	testTask.Version++
	err = r.db.Model(&table2.TestTask{}).Where("id = ?", req.TestTaskID).Update("version", testTask.Version).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("update test task version fail, err: %v", err)))
		return
	}

	for _, useCase := range cases {
		useCase.Version = testTask.Version
		useCase.TaskID = testTask.ID
		useCase.State = table2.CaseStatus_Pending
		useCase.Response = "null"
		err = r.db.Model(&table2.UseCase{}).Where("id = ?", useCase.ID).Updates(useCase).Error
		if err != nil {
			c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("update cases fail, err: %v", err)))
			return
		}
	}

	var useCases []*proto.UseCase
	for _, useCase := range cases {
		useCases = append(useCases, &proto.UseCase{
			Name:    useCase.CaseName,
			CaseId:  useCase.ID,
			Version: useCase.Version,
			Request: useCase.Request,
		})
	}

	var template table2.Template
	err = r.db.Where("branch_name = ?", config.ClassBranch).First(&template).Omit("ctx_meta").Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get template: %v", err)))
		return
	}

	var taskConfig *proto.TaskConfig = &proto.TaskConfig{
		EnvVars: map[string]string{},
	}
	if testTask.CollectedCtx != "" {
		var collectedCtxMeta CollectedCtxMeta
		err = json.Unmarshal([]byte(testTask.CollectedCtx), &collectedCtxMeta)
		if err != nil {
			c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal collected context meta: %v", err)))
			return
		}

		ctxLogConfig := convertCollectMeta(collectedCtxMeta)
		jsonbytes, err := json.Marshal(ctxLogConfig)
		if err != nil {
			c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal ctxLogConfig: %v", err)))
			return
		}
		taskConfig = &proto.TaskConfig{
			EnvVars: map[string]string{
				"ctx_log_config": string(jsonbytes),
			},
		}
	}

	cli, err := r.testClient.GetClient(app.TestServiceAddr, app.CloudName, req.SandBox)
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("GetClient fail: %v", err)))
		return
	}

	stream, err := cli.ExecuteTask(context.Background(), &proto.TaskRequest{
		TaskId: testTask.ID,
		Branch: config.MRBranch,
		App:    app.Name,
		Config: taskConfig,
		Cases:  useCases,
	})

	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("ExecuteTask fail: %v", err)))
		return
	}

	ctx, cancel := context.WithCancel(context.Background())

	taskCtx := &TaskCtx{
		TestTaskID: req.TestTaskID,
		Version:    testTask.Version,
		cancel:     cancel,
	}

	r.taskStore.Store(req.TestTaskID, taskCtx)
	go r.processTaskMessage(ctx, stream, taskCtx)

	c.JSON(200, r.createResponseWithPayload(testTask.Version))

}

func (r *api) processTaskMessage(ctx context.Context, stream proto.TaskController_ExecuteTaskClient, taskCtx *TaskCtx) {
	defer func() {
		r.taskStore.Delete(taskCtx.TestTaskID)
		taskCtx.cancel()
		stream.CloseSend()
	}()

	var index int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
			progress, err := stream.Recv()
			if err == io.EOF {
				log.Infof(context.Background(), "Stream closed")
				return
			}
			if err != nil {
				log.Errorf(context.Background(), "Stream closed err: %v", err)
				r.db.Model(&table2.TestTask{}).Where("id = ?", taskCtx.TestTaskID).Update("state", table2.TaskStatus_BuildingFail)
				return
			}

			switch content := progress.Content.(type) {
			case *proto.TaskEvent_TaskStatus:
				log.Infof(context.Background(), "Received TaskStatus: %v", content.TaskStatus)
				r.processTaskStatus(content.TaskStatus, taskCtx.TestTaskID)

			case *proto.TaskEvent_CaseResult:
				r.processCaseResult(content.CaseResult)

			case *proto.TaskEvent_LogEntry:
				if content.LogEntry.Message == "" {
					continue
				}
				r.processTaskLog(content.LogEntry, taskCtx.TestTaskID, taskCtx.Version, index)
				index++

			default:
				log.Errorf(context.Background(), "Unknown event type")
			}

		}
	}
}

func (r *api) processTaskStatus(taskStatus *proto.TaskStatus, taskID string) {
	if taskStatus.TaskId == "ping" {
		return
	}
	var status table2.TaskStatus
	switch taskStatus.Phase {
	case proto.TaskPhase_INITIALIZING, proto.TaskPhase_CLONING:
		status = table2.TaskStatus_Initializing
	case proto.TaskPhase_PREPARING_BUILDING_ENV, proto.TaskPhase_BUILDING:
		status = table2.TaskStatus_Building
	case proto.TaskPhase_STARTING_SERVICE:
		status = table2.TaskStatus_ServiceRunning
	case proto.TaskPhase_RUNNING_CASES:
		status = table2.TaskStatus_CaseRunning
	case proto.TaskPhase_COMPLETED:
		status = table2.TaskStatus_Finished

	case proto.TaskPhase_INITIALIZING_Failed, proto.TaskPhase_CLONING_Failed:
		status = table2.TaskStatus_InitializingFail
	case proto.TaskPhase_PREPARING_BUILDING_ENV_Failed, proto.TaskPhase_BUILDING_Failed:
		status = table2.TaskStatus_BuildingFail
	case proto.TaskPhase_STARTING_SERVICE_Failed:
		status = table2.TaskStatus_ServiceRunningFail
	case proto.TaskPhase_RUNNING_CASES_Failed:
		status = table2.TaskStatus_CaseRunningFail
	}
	r.db.Model(&table2.TestTask{}).Where("id = ?", taskID).Update("state", status)
}

func (r *api) processTaskLog(logEntry *proto.LogEntry, taskID string, version int64, index int64) {
	var tableLog table2.Log

	var content string
	content = fmt.Sprintf("[%s] %s", logEntry.Source, logEntry.Message)

	tableLog.Index = index
	tableLog.Content = content
	tableLog.TaskID = taskID
	tableLog.Version = version
	tableLog.Level = int(logEntry.Level)
	tableLog.Timestamp = logEntry.Timestamp.AsTime().Unix()
	err := r.db.Create(&tableLog).Error
	if err != nil {
		log.Errorf(context.Background(), "create log fail, err: %v", err)
	}
}

func (r *api) GetTestTask(c *gin.Context) {
	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID != 0 {
		var testTask table2.TestTask
		err = r.db.Where("config_id = ?", req.ConfigID).Find(&testTask).Error
		if err != nil {
			c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get test task status fail, err: %v", err)))
			return
		}

		c.JSON(200, r.createResponseWithPayload(testTask))
	} else if req.TestTaskID != "" {
		var testTask table2.TestTask
		err = r.db.Where("id = ?", req.TestTaskID).Find(&testTask).Error
		if err != nil {
			c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get test task status fail, err: %v", err)))
			return
		}

		c.JSON(200, r.createResponseWithPayload(testTask))
	} else {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("test taskID or configID is required"))
		return
	}
}

func (r *api) GetCaseStatus(c *gin.Context) {
	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var caseStatus table2.CaseStatus
	err = r.db.Where("id = ?", req.UseCaseID).Find(&caseStatus).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get case status fail, err: %v", err)))
		return
	}

	c.JSON(200, r.createResponseWithCustomErr("case status"))
}

func (r *api) GetAllCases(c *gin.Context) {
	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var cases []table2.UseCase
	err = r.db.Where("task_id = ?", req.TestTaskID).Find(&cases).Error
	if err != nil {
		c.JSON(500, r.createResponseWithCustomErr(fmt.Sprintf("get all cases fail, err: %v", err)))
		return
	}

	c.JSON(200, r.createResponseWithPayload(cases))
}

func (r *api) TerminateTask(c *gin.Context) {
	r.lock.Lock()
	defer r.lock.Unlock()

	var req view.QueryParam

	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	taskCtx, ok := r.taskStore.Load(req.TestTaskID)
	if !ok {
		c.JSON(500, r.createResponseWithCustomErr("task not found"))
		return
	}

	taskCtx.(*TaskCtx).cancel()
	r.db.Model(&table2.TestTask{}).Where("id = ?", req.TestTaskID).Update("state", table2.TaskStatus_Canceled)

	c.JSON(200, r.createResponseWithPayload("task terminated"))
}

func DurationToMillisecondsString(pbDur *durationpb.Duration) string {
	if pbDur == nil {
		return ""
	}

	goDur := pbDur.AsDuration()

	milliseconds := goDur.Milliseconds()

	return strconv.FormatInt(milliseconds, 10)
}
