package scheduler

import (
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"git.in.zhihu.com/zrec/zag-driver/pkg/framework/common/env"
	"slices"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zagMap "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"
	"git.in.zhihu.com/zrec/zag-driver/pkg/core/driver/entities"
	zagHandler "git.in.zhihu.com/zrec/zrec-framework/pkg/core/strategy"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/strategy/graph"
)

const ZagSamplingRate = "ZAG_SAMPLING_RATE"

type GraphScheduler struct {
	zagDriver    *zagMap.ZagDriverImpl[model.FrameworkContext]
	graphOptions *service.Option
}

func NewGraphScheduler(graphOptions *service.Option) (*GraphScheduler, error) {
	zagDriver, _, err := newZagDriver(graphOptions.Graphs)
	if err != nil {
		return nil, err
	}
	return &GraphScheduler{
		zagDriver:    zagDriver,
		graphOptions: graphOptions,
	}, nil
}

func newZagDriver(graphConfigPath []service.Graph) (
	driver *zagMap.ZagDriverImpl[model.FrameworkContext],
	scenes []string,
	err error,
) {
	scenes = make([]string, 0, len(graphConfigPath))
	zagGraphs := make([]*graph.Graph, 0, len(graphConfigPath))
	for _, currGraph := range graphConfigPath {
		zagGraph := zagHandler.Declare2Graph[context.Context, user.User, item.Item](currGraph.Path)
		if zagGraph == nil {
			return nil, nil, fmt.Errorf("invalid graph config: %s", currGraph)
		}
		zagGraphs = append(zagGraphs, zagGraph)
		scenes = append(scenes, zagGraph.GetName())
	}

	driverConfig := entities.NewDriverConfig()
	driverConfig.SetMaxConcurrency(65536)
	driverConfig.SetUsePool(false)

	driverConfig.SetOpenSamplingLog(true)

	samplingRate, _ := strconv.ParseFloat(env.GetEnv(ZagSamplingRate), 64)
	driverConfig.SetSamplingRate(samplingRate)
	zagDriver := zagHandler.GraphToZagDriverMultiple[context.Context, user.User, item.Item](zagGraphs, driverConfig)

	return zagDriver, scenes, nil
}

func (r *GraphScheduler) getGraphOption(name string) (*service.Graph, error) {
	index := slices.IndexFunc(r.graphOptions.Graphs, func(opt service.Graph) bool {
		return opt.Scene == name
	})
	if index == -1 {
		return nil, fmt.Errorf("graph GetGraphOption %s not found", name)
	}
	currGraph := r.graphOptions.Graphs[index]
	return &currGraph, nil
}
