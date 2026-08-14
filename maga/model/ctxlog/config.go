package ctxlog

import (
	"encoding/json"
	"fmt"
)

func ParseConfig(configJSON string) (*CtxLogConfig, error) {
	var config CtxLogConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}
	return &config, nil
}
