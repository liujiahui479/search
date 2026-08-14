package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	zagMap "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/tools/safe_group"
)

func (r *GraphScheduler) Run(
	ctx context.Context,
	graphName string,
	frameworkContext *model.FrameworkContext,
) (*model.FrameworkContext, error) {
	serviceName := zae.Service()
	zoneID := frameworkContext.RequestContext.GetBizContext().ZoneID
	currGraph, err := r.getGraphOption(graphName)
	if err != nil {
		if !isTestEnvironment() {
			statsd.Increment(fmt.Sprintf(GraphNotFoundCnt, serviceName, graphName, zoneID))
		}
		return nil, err
	}
	statsd.Increment(fmt.Sprintf(RequestCnt, serviceName, currGraph.Scene, zoneID))
	response, err := ZagRun(ctx, r.zagDriver, frameworkContext, currGraph)
	if err == nil {
		statsd.Increment(fmt.Sprintf(ResponseCnt, serviceName, currGraph.Scene, zoneID))
	} else if errors.Is(err, timeOutErr) {
		statsd.Increment(fmt.Sprintf(timeOutCnt, serviceName, currGraph.Scene, zoneID))
	}
	return response, err
}

func isTestEnvironment() bool {
	switch zae.Environment() {
	case zae.EnvDevelop, zae.EnvTesting, zae.EnvCI:
		return true
	}
	sandboxID := os.Getenv("ZAE_SANDBOX_ID")
	return os.Getenv("ZAE_DEBUG_CONTAINER_ID") != "" || (sandboxID != "" && sandboxID != zae.NonSandboxDeployID)
}

func ZagRun(
	ctx context.Context,
	zagDriver *zagMap.ZagDriverImpl[model.FrameworkContext],
	frameworkContext *model.FrameworkContext,
	graph *service.Graph,
) (*model.FrameworkContext, error) {
	requestID := frameworkContext.RequestContext.GetCommonContext().RequestId()
	nodeChannel, err := zagDriver.RunRequest(ctx, frameworkContext, graph.Scene, int64(graph.TimeOut/time.Millisecond), requestID)
	if err != nil {
		log.Errorf(ctx, "zag run error: %v", err)
		return nil, zagRunErr
	}

	err = safe_group.SafeRun(func() error {
		for {
			select {
			case nodeName := <-nodeChannel:
				if nodeName == graph.ResponseLogic {
					return nil
				}
			case <-ctx.Done():
				return timeOutErr
			}
		}
	}, "wait-done")

	return frameworkContext, err
}
