package resource

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	api "git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	zagdriver "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/service/predictor"
)

func (r *resource) newPredictor(res option.Resource[option.Predictor]) (api.PredictorServer, error) {
	opt := res.Options
	switch res.Driver {
	case "v1":
		defaultDriver, err := r.getZagDriver(opt.DefaultZagDriver)
		if err != nil {
			return nil, err
		}

		driverMap := make(map[int32]*zagdriver.ZagDriverImpl[model.FrameworkContext], len(opt.ZagDriverMapByZoneID))
		for zoneID, driverName := range opt.ZagDriverMapByZoneID {
			driver, err := r.getZagDriver(driverName)
			if err != nil {
				return nil, err
			}

			driverMap[zoneID] = driver
		}

		return predictor.NewV1(defaultDriver, driverMap)
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}
