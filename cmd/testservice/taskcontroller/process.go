package taskcontroller

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/testservice/caseclient"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	api "git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/types/known/durationpb"
)

func (s *TestControllerServer) executeTask(ctx context.Context, taskID string, req *api.TaskRequest, taskCtx *TaskContext) error {
	taskspace := taskCtx.taskSpace

	s.updateTaskStatus(taskID, api.TaskPhase_CLONING, "Cloning repository")
	if err := s.gitClone(ctx, taskID, req.GetBranch(), taskspace); err != nil {
		s.updateTaskStatus(taskID, api.TaskPhase_CLONING_Failed, "git clone failed")
		return errors.Wrap(err, "git clone failed")
	}

	s.updateTaskStatus(taskID, api.TaskPhase_PREPARING_BUILDING_ENV, "Preparing build environment")
	if err := s.prepareBuildEnv(ctx, taskID, taskspace); err != nil {
		s.updateTaskStatus(taskID, api.TaskPhase_PREPARING_BUILDING_ENV_Failed, "prepare build environment failed:"+err.Error())
		return errors.Wrap(err, "prepare build environment failed")
	}

	s.updateTaskStatus(taskID, api.TaskPhase_BUILDING, "Building service")
	err := s.buildService(ctx, taskID, taskspace, req.App)
	if err != nil {
		s.updateTaskStatus(taskID, api.TaskPhase_BUILDING_Failed, "build service failed:"+err.Error())
		return errors.Wrap(err, "build service failed")
	}

	serverConfigPath := filepath.Join(taskspace, fmt.Sprintf("auto_config/%s/service/service.yaml", req.GetApp()))
	s.updateTaskStatus(taskID, api.TaskPhase_STARTING_SERVICE, "Starting service")
	err = s.startService(ctx, taskID, taskspace, serverConfigPath, taskCtx)
	if err != nil {
		s.updateTaskStatus(taskID, api.TaskPhase_STARTING_SERVICE_Failed, "start service failed:"+err.Error())
		return errors.Wrap(err, "start service failed")
	}
	fmt.Println("start service success")

	s.updateTaskStatus(taskID, api.TaskPhase_RUNNING_CASES, "Running cases")
	err = s.runTestCases(ctx, taskID, req.GetApp(), req.GetCases(), fmt.Sprint(taskCtx.servicePort), taskCtx.taskSpace)
	if err != nil {
		s.updateTaskStatus(taskID, api.TaskPhase_RUNNING_CASES_Failed, "run test cases failed:"+err.Error())
		return errors.Wrap(err, "run test cases failed")
	}

	s.updateTaskStatus(taskID, api.TaskPhase_COMPLETED, "Task completed")
	return nil
}

func (s *TestControllerServer) gitClone(ctx context.Context, taskID, branch, path string) error {

	token := os.Getenv("TEST_GIT_TOKEN")
	if token == "" {
		return errors.New("TEST_GIT_TOKEN is not set")
	}
	url := fmt.Sprintf("https://oauth2:%s@git.in.zhihu.com/ad-engine/tower.git", token)

	cmd := exec.CommandContext(ctx, "git", "clone", "--branch", branch, url, path)
	return s.runCommand(taskID, cmd, "dev-system")
}

func (s *TestControllerServer) prepareBuildEnv(ctx context.Context, taskID, taskspace string) error {

	token := os.Getenv("TEST_GIT_TOKEN")
	if token == "" {
		return errors.New("TEST_GIT_TOKEN is not set")
	}

	url := fmt.Sprintf(`url.https://oauth2:%s@git.in.zhihu.com/.insteadOf`, token)

	gitCmd := exec.CommandContext(ctx, "git", "config", "--global", "--add",
		url, "git@git.in.zhihu.com:")
	if err := s.runCommand(taskID, gitCmd, "git-config"); err != nil {
		return errors.Wrap(err, "git config failed")
	}

	gitCmd = exec.CommandContext(ctx, "git", "config", "--global", "--add",
		url, "https://git.in.zhihu.com/")
	if err := s.runCommand(taskID, gitCmd, "git-config"); err != nil {
		return errors.Wrap(err, "git config failed")
	}

	if err := s.retryCommand(ctx, taskID, taskspace, 3, "go", "mod", "tidy"); err != nil {
		return errors.Wrap(err, "go mod tidy failed")
	}

	if err := s.retryCommand(ctx, taskID, taskspace, 3, "go", "mod", "download"); err != nil {
		return errors.Wrap(err, "go mod download failed")
	}

	return nil
}

func (s *TestControllerServer) buildService(ctx context.Context, taskID, taskspace string, reqAppName string) error {
	appName := os.Getenv("TOWER_BUSINESS_NAME")
	if appName == "" {
		appName = strings.ReplaceAll(reqAppName, "-", "_")
	}
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", appName, "-o", "bin/", "cmd/launch/main.go")
	cmd.Dir = taskspace
	if err := s.runCommand(taskID, cmd, "dev-system"); err != nil {
		return err
	}
	return nil
}

func (s *TestControllerServer) startService(ctx context.Context, taskID, taskspace, serverConfigPath string, taskCtx *TaskContext) error {

	execProgram := filepath.Join(taskspace, "bin/main")
	cmd := exec.CommandContext(ctx, execProgram, serverConfigPath, fmt.Sprint(taskCtx.checkHealthPort), fmt.Sprint(taskCtx.servicePort))
	cmd.Env = append(os.Environ(), "ctx_log_config="+taskCtx.ctxLogConfig)
	cmd.Dir = taskspace

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	go s.captureLogs(taskID, stdout, "service")
	go s.captureErrorLogs(taskID, stderr, "service")

	if err := cmd.Start(); err != nil {
		return err
	}
	taskCtx.serviceCmd = cmd

	procDone := make(chan error, 1)
	go func() {
		procDone <- cmd.Wait()
	}()

	httpClient := &http.Client{
		Timeout: 100 * time.Millisecond,
	}

	timeout := time.After(300 * time.Second)
	for {
		select {
		case <-time.After(1 * time.Second):

			req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://localhost:%d/check_health", taskCtx.checkHealthPort), nil)
			resp, err := httpClient.Do(req)
			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return nil
				}
			}
		case <-timeout:
			fmt.Println("service startup timeout")
			return errors.New("service startup timeout")
		case err := <-procDone:
			fmt.Println("service process crashed")

			if err != nil {
				return fmt.Errorf("service process crashed: %w", err)
			}
			return errors.New("service exited unexpectedly")

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *TestControllerServer) runTestCases(ctx context.Context, taskID string, appName string,
	cases []*api.UseCase, servicePort string, space string) error {
	for _, tc := range cases {
		start := time.Now()
		result := &api.CaseResult{
			CaseId: tc.GetCaseId(),
			Status: api.CaseStatus_RUNNING,
		}
		s.sendResult(taskID, result)

		caseClient, err := caseclient.GetCaseClient(appName)
		if err != nil {
			return errors.Wrap(err, "case client not found")
		}

		pvId := fmt.Sprintf("%s_%d", tc.CaseId, tc.Version)
		resp, err := caseClient.RunTestCase(ctx, servicePort, pvId, tc.GetRequest())
		duration := time.Since(start)

		result.Duration = durationpb.New(duration)
		if err != nil {
			result.Status = api.CaseStatus_FAILED
			result.Response = err.Error()
			s.sendResult(taskID, result)
			s.sendLog(taskID, &api.LogEntry{
				Level:   api.LogLevel_ERROR,
				Message: fmt.Sprintf("run test case failed: %v", err),
				Source:  "taskcontroller",
			})
			continue
		}

		time.Sleep(700 * time.Millisecond)

		ctxLog, err := ctxlog.AggregateCtxLogs2String(space)
		if err != nil {
			ctxLog = "{\"error\":\"" + err.Error() + "\"}"
		}
		err = ctxlog.ClearAggregateCtxLogs(space)
		if err != nil {
			fmt.Println("clear ctx logs failed", err)
		}
		result.CtxLog = ctxLog

		result.Status = api.CaseStatus_PASSED
		result.Response = resp
		s.sendResult(taskID, result)
		time.Sleep(500 * time.Millisecond)

	}

	return nil
}

func (s *TestControllerServer) retryCommand(ctx context.Context, taskID string, cmdDir string, maxRetries int, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command provided")
	}

	var lastErr error

	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			cmd := exec.CommandContext(ctx, args[0], args[1:]...)
			cmd.Dir = cmdDir

			if err := s.runCommand(taskID, cmd, "dev-system"); err != nil {
				lastErr = err
				log.Printf("command '%s' attempt %d failed: %v", args[0], i+1, err)
				time.Sleep(time.Second)
				continue
			}

			log.Printf("command '%s' succeeded on attempt %d", args[0], i+1)
			return nil
		}
	}

	return fmt.Errorf("command '%s' failed after %d attempts, last error: %v",
		args[0], maxRetries, lastErr)
}
