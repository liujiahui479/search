package scheduler

import (
	"errors"
)

var (
	zagRunErr      = errors.New("zag_run_error")
	closedErr      = errors.New("node_channel_closed")
	responseNilErr = errors.New("response_is_nil")
	timeOutErr     = errors.New("zag_timeout")
)

const (
	RequestCnt       = "engine.service.%s.graph.%s.zone.%v.request.count"
	ResponseCnt      = "engine.service.%s.graph.%s.zone.%v.response.success.count"
	timeOutCnt       = "engine.service.%s.graph.%s.zone.%v.response.timeout.count"
	GraphNotFoundCnt = "engine.service.%s.graph.%s.zone.%v.not_found.count"
)
