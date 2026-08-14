package taskcontroller

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"google.golang.org/protobuf/types/known/timestamppb"

	api "git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
)

type TestControllerServer struct {
	api.UnimplementedTaskControllerServer
	tasks       sync.Map
	workerPool  chan struct{}
	workDir     string
	portManager *PortManager
}

type TaskContext struct {
	cancel     context.CancelFunc
	logChan    chan *api.LogEntry
	resultChan chan *api.CaseResult
	taskStatus chan *api.TaskStatus
	status     *api.TaskStatus
	serviceCmd *exec.Cmd
	serviceURL string
	taskSpace  string
	lock       sync.Mutex

	checkHealthPort int
	servicePort     int
	releaseOnce     sync.Once

	ctxLogConfig string
}

const (
	maxParallel = 10
)

func NewTestControllerServer() *TestControllerServer {
	workDir, err := CreateWorkDir("test-env")
	fmt.Println("workDir", workDir)
	if err != nil {
		log.Fatalf("Failed to create work directory: %v", err)
	}

	os.Setenv("GOPRIVATE", "git.in.zhihu.com")
	os.Setenv("GOPROXY", "https://goproxy.in.zhihu.com,https://goproxy.cn,https://goproxy.io,https://proxy.golang.org")
	os.Setenv("DEBUG", "true")
	os.Setenv("ZAG_SAMPLING_RATE", "100")
	res := &TestControllerServer{
		workDir:     workDir,
		portManager: NewPortManager(),
	}
	err = res.preBuild()
	if err != nil {
		log.Printf("Failed to pre-build: %v", err)
	}
	return res
}

func (s *TestControllerServer) ExecuteTask(req *api.TaskRequest, stream api.TaskController_ExecuteTaskServer) error {
	ctx, cancel := context.WithCancel(stream.Context())
	defer cancel()

	taskID := req.TaskId + "-" + uuid.New().String()

	servicePort, checkHealthPort, err := s.portManager.AcquirePorts()
	if err != nil {
		return status.Error(codes.Internal, err.Error())
	}

	taskspace, err := createTaskSpace(s.workDir, taskID)
	if err != nil {
		return status.Error(codes.Internal, err.Error())
	}
	defer os.RemoveAll(taskspace)

	if req.Config == nil || req.Config.EnvVars == nil {
		req.Config = &api.TaskConfig{
			EnvVars: make(map[string]string),
		}
	}

	taskCtx := &TaskContext{
		logChan:      make(chan *api.LogEntry, 100000),
		resultChan:   make(chan *api.CaseResult, 10000),
		taskStatus:   make(chan *api.TaskStatus, 1000),
		ctxLogConfig: req.Config.EnvVars["ctx_log_config"],
		status: &api.TaskStatus{
			TaskId:     taskID,
			Phase:      api.TaskPhase_INITIALIZING,
			UpdateTime: timestamppb.Now(),
		},
		checkHealthPort: checkHealthPort,
		servicePort:     servicePort,
		taskSpace:       taskspace,
	}
	s.tasks.Store(taskID, taskCtx)
	defer s.tasks.Delete(taskID)

	go func() {

		heartbeatTicker := time.NewTicker(5 * time.Second)
		defer heartbeatTicker.Stop()
		for {
			select {
			case <-heartbeatTicker.C:
				if err := stream.Send(&api.TaskEvent{
					Content: &api.TaskEvent_TaskStatus{TaskStatus: &api.TaskStatus{
						TaskId:  "ping",
						Phase:   api.TaskPhase_UNKNOWN,
						Message: "heartbeat",
					}},
				}); err != nil {
					log.Printf("Failed to send heartbeat: %v", err)
					return
				}
			case logEntry := <-taskCtx.logChan:
				if err := stream.Send(&api.TaskEvent{
					Content: &api.TaskEvent_LogEntry{LogEntry: logEntry},
				}); err != nil {
					log.Printf("Failed to send logEntry: %v", err)
					return
				}
			case result := <-taskCtx.resultChan:
				log.Println("result case result:", result)
				if err := stream.Send(&api.TaskEvent{
					Content: &api.TaskEvent_CaseResult{CaseResult: result},
				}); err != nil {
					log.Printf("send result case result error: %v", err)
					return
				}
			case taskStatus := <-taskCtx.taskStatus:
				log.Println("taskStatus case taskStatus:", taskStatus)
				if err := stream.Send(&api.TaskEvent{
					Content: &api.TaskEvent_TaskStatus{TaskStatus: taskStatus},
				}); err != nil {
					log.Printf("send task status result error: %v", err)
					return
				}
			case <-ctx.Done():
				err := ctx.Err()
				switch err {
				case context.Canceled:
					log.Printf("Context was canceled (client disconnected)")
				case context.DeadlineExceeded:
					log.Printf("Context deadline exceeded (timeout)")
				default:
					log.Printf("Context done with error: %v", err)
				}
				fmt.Println("ctx-done")
				return
			}
		}
	}()

	go func() {

		defer func() {
			taskCtx.releaseOnce.Do(func() {

				if taskCtx.serviceCmd != nil && taskCtx.serviceCmd.Process != nil {
					taskCtx.serviceCmd.Process.Kill()
				}

				s.portManager.ReleasePorts(servicePort, checkHealthPort)
				close(taskCtx.logChan)
				close(taskCtx.resultChan)
				close(taskCtx.taskStatus)
			})
		}()

		if err := s.executeTask(ctx, taskID, req, taskCtx); err != nil {
			s.sendLog(taskID, &api.LogEntry{
				Level:   api.LogLevel_ERROR,
				Message: fmt.Sprintf("Task failed: %v", err),
				Source:  "dev-system",
			})
			time.Sleep(25 * time.Second)
			cancel()
		}

		s.sendLog(taskID, &api.LogEntry{
			Level:   api.LogLevel_INFO,
			Message: "Task finished",
			Source:  "dev-system",
		})
		time.Sleep(25 * time.Second)
		cancel()
	}()

	select {
	case <-ctx.Done():
		return nil
	case <-time.After(30 * time.Minute):
		return status.Error(codes.DeadlineExceeded, "task timeout")
	}
}

func createTaskSpace(workDir, taskID string) (string, error) {
	taskspace := filepath.Join(workDir, fmt.Sprintf("%s-%s", taskID, uuid.New().String()))

	if err := os.MkdirAll(taskspace, 0755); err != nil {
		return "", errors.Wrap(err, "create workspace failed")
	}
	return taskspace, nil
}

func (s *TestControllerServer) preBuild() error {
	taskID := "preBuild" + "-" + uuid.New().String()
	taskspace, err := createTaskSpace(s.workDir, taskID)
	if err != nil {
		return status.Error(codes.Internal, err.Error())
	}
	taskCtx := &TaskContext{
		logChan:    make(chan *api.LogEntry, 1000),
		resultChan: make(chan *api.CaseResult, 1000),
		taskStatus: make(chan *api.TaskStatus, 1000),
		status: &api.TaskStatus{
			TaskId:     taskID,
			Phase:      api.TaskPhase_INITIALIZING,
			UpdateTime: timestamppb.Now(),
		},
		checkHealthPort: 0,
		servicePort:     0,
		taskSpace:       taskspace,
	}
	s.tasks.Store(taskID, taskCtx)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)

	go func() {
		defer func() {
			taskCtx.releaseOnce.Do(func() {
				os.RemoveAll(taskspace)
				s.tasks.Delete(taskID)
				close(taskCtx.logChan)
				close(taskCtx.resultChan)
				close(taskCtx.taskStatus)
				cancel()
			})
		}()
		err = s.gitClone(ctx, taskID, "master", taskspace)
		if err != nil {
			log.Println("git clone failed", err)
			return
		}
		log.Println("git clone success")
		err = s.prepareBuildEnv(ctx, taskID, taskspace)
		if err != nil {
			log.Println("prepare build env failed", err)
			return
		}
		log.Println("prepare build env success")
		appName := os.Getenv("TOWER_BUSINESS_NAME")
		err = s.retryCommand(ctx, taskID, taskspace, 3, "go", "build", "-tags", appName, "-o", "bin/", "cmd/launch/main.go")
		if err != nil {
			log.Println("pre build service failed", err)
			return
		}
		log.Println("prebuild service success")
	}()

	select {
	case <-ctx.Done():
		return nil
	case <-time.After(10 * time.Second):
		return fmt.Errorf("prebuild timeout, please check the logs for more details")
	}
}
