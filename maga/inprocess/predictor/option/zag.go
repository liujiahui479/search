package option

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zagdriver "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"
	"git.in.zhihu.com/zrec/zag-driver/pkg/core/driver/entities"
	zagHandler "git.in.zhihu.com/zrec/zrec-framework/pkg/core/strategy"
)

type ZagDriver struct {
	GraphConfig string `yaml:"graphConfig"`
	Scenes      string `yaml:"scenes"`
}

func NewZagDriver(options ZagDriver) *zagdriver.ZagDriverImpl[model.FrameworkContext] {
	graph := zagHandler.Declare2Graph[modelContext.Context, modelUser.User, modelItem.Item](options.GraphConfig)

	driverConfig := entities.NewDriverConfig()
	driverConfig.SetMaxConcurrency(65536)
	driverConfig.SetUsePool(false)
	driverConfig.SetOpenSamplingLog(true)
	driverConfig.SetSamplingRate(0.01)
	zagDriver := zagHandler.GraphToZagDriver[modelContext.Context, modelUser.User, modelItem.Item](graph, driverConfig)
	zagDriver.ToString(options.Scenes)

	return zagDriver
}
