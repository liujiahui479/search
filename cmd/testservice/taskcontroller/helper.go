package taskcontroller

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	api "git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func CreateWorkDir(dirName string) (string, error) {
	currentDir, err := FindRootDir()
	if err != nil {
		return "", fmt.Errorf("failed to find root directory: %v", err)
	}
	parentDir := filepath.Dir(currentDir)
	newDir := filepath.Join(parentDir, dirName)

	err = os.MkdirAll(newDir, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("failed to create directory %s: %v", newDir, err)
	}

	return newDir, nil
}

func CreatNewTaskDirectory(baseDir, newDirName string) (string, error) {
	newDirPath := filepath.Join(baseDir, newDirName)
	err := os.MkdirAll(newDirPath, os.ModePerm)
	if err != nil {
		return "", fmt.Errorf("failed to create directory %s: %v", newDirPath, err)
	}
	absPath, err := filepath.Abs(newDirPath)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path of directory %s: %v", newDirPath, err)
	}
	return absPath, nil
}

func FindRootDir() (string, error) {

	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("获取工作目录失败: %v", err)
	}

	for {

		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return dir, nil
		} else if !os.IsNotExist(err) {

			return "", fmt.Errorf("检查go.mod失败: %v", err)
		}

		parentDir := filepath.Dir(dir)
		if parentDir == dir {

			return "", fmt.Errorf("未找到go.mod文件")
		}
		dir = parentDir
	}
}

func (s *TestControllerServer) captureLogs(taskID string, reader io.Reader, source string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		s.sendLog(taskID, &api.LogEntry{
			Timestamp: timestamppb.Now(),
			Level:     api.LogLevel_INFO,
			Message:   scanner.Text(),
			Source:    source,
		})
	}
}

func (s *TestControllerServer) captureErrorLogs(taskID string, reader io.Reader, source string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		s.sendLog(taskID, &api.LogEntry{
			Timestamp: timestamppb.Now(),
			Level:     api.LogLevel_ERROR,
			Message:   scanner.Text(),
			Source:    source,
		})
	}
}

func (s *TestControllerServer) updateTaskStatus(taskID string, phase api.TaskPhase, message string) {
	fmt.Println("update task status", taskID, phase, message)
	if value, ok := s.tasks.Load(taskID); ok {
		taskCtx := value.(*TaskContext)
		taskCtx.status.Phase = phase
		taskCtx.status.Message = message
		taskCtx.status.UpdateTime = timestamppb.Now()
		taskCtx.taskStatus <- taskCtx.status
	} else {
		log.Printf("Task %s not found", taskID)
	}
}

func (s *TestControllerServer) sendLog(taskID string, entry *api.LogEntry) {
	if value, ok := s.tasks.Load(taskID); ok {
		taskCtx := value.(*TaskContext)
		select {
		case taskCtx.logChan <- entry:
		default:
			log.Printf("Task %s log buffer full", taskID)
		}
	}
}

func (s *TestControllerServer) sendResult(taskID string, result *api.CaseResult) {
	if value, ok := s.tasks.Load(taskID); ok {
		taskCtx := value.(*TaskContext)
		select {
		case taskCtx.resultChan <- result:
		default:
			log.Printf("Task %s result buffer full", taskID)
		}
	} else {
		log.Printf("Task %s not found", taskID)
	}
}

func (s *TestControllerServer) runCommand(taskID string, cmd *exec.Cmd, source string) error {
	s.sendLog(taskID, &api.LogEntry{
		Level:   api.LogLevel_INFO,
		Message: fmt.Sprintf("Running: %s", cmd.String()),
		Source:  source,
	})

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	go s.captureLogs(taskID, stdout, source)
	go s.captureErrorLogs(taskID, stderr, source)

	if err := cmd.Start(); err != nil {
		return err
	}

	if err := cmd.Wait(); err != nil {
		return errors.Wrapf(err, "command failed: %s", cmd.String())
	}
	return nil
}
