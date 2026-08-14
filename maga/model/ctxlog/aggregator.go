package ctxlog

import (
	"context"
	"encoding/json"
	"fmt"
	"git.in.zhihu.com/go/base/telemetry/log"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

func AggregateCtxLogs(dirPath string) (*CtxLog, error) {
	dirPath = filepath.Join(dirPath, ctxLogOutputDir)

	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory %s does not exist", dirPath)
	}

	files, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %w", dirPath, err)
	}

	aggregatedLog := &CtxLog{
		ID:           generateLogID(),
		LogicCtxLogs: make(map[string]*LogicCtxLog),
	}

	var processedFiles []string

	for _, file := range files {

		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".json") {
			continue
		}

		filePath := filepath.Join(dirPath, file.Name())

		ctxLog, err := parseCtxLogFile(filePath)
		if err != nil {
			log.Warnf(context.Background(), "Warning: failed to parse file %s: %v\n", filePath, err)
			continue
		}

		if ctxLog.LogicCtxLogs != nil {
			for logicName, logicCtxLog := range ctxLog.LogicCtxLogs {

				aggregatedLog.LogicCtxLogs[logicName] = logicCtxLog
			}
		}

		processedFiles = append(processedFiles, file.Name())
	}

	if len(processedFiles) == 0 {
		return nil, fmt.Errorf("no valid JSON files found in directory %s", dirPath)
	}
	return aggregatedLog, nil
}

func parseCtxLogFile(filePath string) (*CtxLog, error) {

	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var ctxLog CtxLog
		if err := json.Unmarshal([]byte(line), &ctxLog); err != nil {

			continue
		}

		return &ctxLog, nil
	}

	var ctxLog CtxLog
	if err := json.Unmarshal(data, &ctxLog); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON from file %s: %w", filePath, err)
	}

	return &ctxLog, nil
}

func WriteAggregatedLog(aggregatedLog *CtxLog, outputPath string) error {

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	data, err := json.MarshalIndent(aggregatedLog, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal aggregated log: %w", err)
	}

	if err := ioutil.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write to file %s: %w", outputPath, err)
	}
	return nil
}

func AggregateAndSave(inputDir, outputPath string) error {
	aggregatedLog, err := AggregateCtxLogs(inputDir)
	if err != nil {
		return err
	}

	return WriteAggregatedLog(aggregatedLog, outputPath)
}

func AggregateCtxLogs2String(inputDir string) (string, error) {
	aggregatedLog, err := AggregateCtxLogs(inputDir)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(aggregatedLog)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ClearAggregateCtxLogs(inputDir string) error {
	dirPath := filepath.Join(inputDir, ctxLogOutputDir)
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return nil
	}

	return os.RemoveAll(dirPath)
}
