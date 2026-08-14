package resource

import (
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/abdb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/contentfeaturedb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/contenttagdb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/logdb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/usertagdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/thrift-go/video_board_thrift"
	"github.com/chenyanchen/db"
	"github.com/chenyanchen/db/singleflightkv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/userfeaturedb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/videoinfodb"
)

const (
	kvDriverSingleFlight = "single-flight"
	kvDriverCache        = "cache"
	kvDriverRedis        = "redis"
	kvDriverService      = "service"
)

func (r *resource) newUserFeatureKV(res option.Resource[option.KV]) (db.KV[int64, *feature.UserInfo], error) {
	opt := res.Options

	switch res.Driver {
	case kvDriverCache:
		if opt.Source == "" {
			return option.NewCache[int64, *feature.UserInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.getUserFeatureKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return option.NewCache[int64, *feature.UserInfo](res.Name, opt.Cache, src)
	case kvDriverSingleFlight:
		src, err := r.getUserFeatureKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return singleflightkv.New(src)
	case kvDriverService:
		service, err := r.getFeatureService(opt.FeatureService)
		if err != nil {
			return nil, errorCreateResource(res.Name, err)
		}
		return userfeaturedb.New(service, opt.SceneCode, parseZoneTimeouts(opt.ZoneTimeouts), opt.DefaultTimeout), nil
	}

	return nil, errorUnknownDriver(res.Driver)
}

func (r *resource) newContentFeatureBatchKV(res option.Resource[option.KV]) (db.BatchKV[model.FrameUniqueID, *feature.ContentInfo], error) {
	opt := res.Options

	switch res.Driver {
	case kvDriverCache:
		if opt.Source == "" {
			return option.NewBatchKV[model.FrameUniqueID, *feature.ContentInfo](res.Name, opt.Cache, nil)
		}
		src, err := r.getContentFeatureBatchKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return option.NewBatchKV[model.FrameUniqueID, *feature.ContentInfo](res.Name, opt.Cache, src)
	case kvDriverService:
		service, err := r.getFeatureService(opt.FeatureService)
		if err != nil {
			return nil, errorCreateResource(res.Name, err)
		}
		return contentfeaturedb.New(service, opt.SceneCode), nil
	}

	return nil, errorUnknownDriver(res.Driver)
}

func (r *resource) newContentTagBatchKV(res option.Resource[option.KV]) (db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverCache:
		src, err := r.getContentTagBatchKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return option.NewBatchKV[model.FrameUniqueID, *tag_core.ObjectProfile](res.Name, opt.Cache, src)
	case kvDriverService:
		service, err := r.getTagService(opt.TagService)
		if err != nil {
			return nil, err
		}
		return contenttagdb.NewBatchRPC(service, opt.SceneCode, opt.AppGroupCode), nil
	}
	return nil, errorUnknownDriver(res.Driver)
}

func (r *resource) newUserTagKV(res option.Resource[option.KV]) (db.KV[int64, *tag_core.ObjectProfile], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverSingleFlight:
		src, err := r.getUserTagKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return singleflightkv.New(src)
	case kvDriverCache:
		src, err := r.getUserTagKV(opt.Source)
		if err != nil {
			return nil, err
		}
		return option.NewCache[int64, *tag_core.ObjectProfile](res.Name, opt.Cache, src)
	case kvDriverService:
		service, err := r.getTagService(opt.TagService)
		if err != nil {
			return nil, err
		}
		return usertagdb.New(service, opt.SceneCode, opt.AppGroupCode), nil
	}
	return nil, errorUnknownDriver(res.Driver)
}

func (r *resource) newAbKV(res option.Resource[option.KV]) (db.KV[abdb.Key, map[string]string], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverService:
		return abdb.NewAbKV(opt.AbParam), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newLogKV(res option.Resource[option.KV]) (db.KV[logdb.Key, *feature.FeatureSet], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverRedis:
		redis, err := r.getRedis(opt.Redis)
		if err != nil {
			return nil, err
		}

		return logdb.NewLogKV(redis, opt.Expire), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newVideoKV(res option.Resource[option.KV]) (db.BatchKV[int64, *video_board_thrift.Video], error) {
	opt := res.Options
	switch res.Driver {
	case kvDriverService:
		service, err := r.getVideoService(opt.Service)
		if err != nil {
			return nil, err
		}
		return videoinfodb.NewVideoKV(service), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func parseZoneTimeouts(raw map[string]string) map[int32]time.Duration {
	result := make(map[int32]time.Duration, len(raw))
	for k, v := range raw {
		zoneID, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		d, err := time.ParseDuration(v)
		if err != nil {
			continue
		}
		result[int32(zoneID)] = d
	}
	return result
}
