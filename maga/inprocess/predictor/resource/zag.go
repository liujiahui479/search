package resource

import (
	"context"
	"encoding/json"
	"reflect"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/ab"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/featurelog"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/itemfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/itemtagfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/predict"
	magauserfeature "git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/userfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/maga/usertagfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"

	"git.in.zhihu.com/go/base/telemetry/log"
	zagdriver "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/logics/logic_store"
	"github.com/mitchellh/mapstructure"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/coldstartzero"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/crossfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/dumpfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/empty"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/fetch"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/fill"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/followtopicfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/genfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/get5311avg"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/getbf"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/getcostratio"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/horizontalvideoinfo"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/itemredisfeature"
	p2 "git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/predict"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/rerank"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/setredis"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/usercorefeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/usereffectseq"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/userfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/userredisfeature"
)

type zagDriver = *zagdriver.ZagDriverImpl[model.FrameworkContext]

//nolint:unparam
func (r *resource) newZagDriver(res option.Resource[option.ZagDriver]) (zagDriver, error) {
	return option.NewZagDriver(res.Options), nil
}

func (r *resource) registerZagLogics() {

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&ab.AbPrepareLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		abKV, err := r.getAbKV(options.AbKV)
		if err != nil {
			log.Fatalf(context.Background(), "get ab kv: %v", err)
		}
		return ab.NewAbPrepareLogic(name, config, abKV)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&ab.Holdout{}, func(name string, config map[string]string) interface{} {
		return ab.NewHoldout(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&recall.FromContext{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error FromContext: %v %s", err, options.Redis)
		}

		return recall.NewRecallFromContext(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&recall.RetrievalFromContextLeague{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return recall.NewRetrievalFromContextLeague(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&magauserfeature.UserFeatureLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		userFeatureKV, err := r.getUserFeatureKV(options.UserFeatureKV)
		if err != nil {
			log.Fatalf(context.Background(), "get user feature kv: %v", err)
		}

		return magauserfeature.NewUserFeatureLogic(name, config, userFeatureKV)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userfeature.UserFeatureLogic{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		userFeatureKV, err := r.getUserFeatureKV(options.UserFeatureKV)
		if err != nil {
			log.Fatalf(context.Background(), "get user feature kv: %v", err)
		}

		return userfeature.NewUserFeatureLogic(name, config, userFeatureKV)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&usertagfeature.UserTagFeatureLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		userFeatureKV, err := r.getUserTagKV(options.UserTagKV)
		if err != nil {
			log.Fatalf(context.Background(), "get user feature kv: %v", err)
		}

		return usertagfeature.NewUserTagFeatureLogic(name, config, userFeatureKV)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fetch.QueryFeature{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		return fetch.NewQueryFeature(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&itemfeature.ItemZfeatureLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		contentFeatureKV, err := r.getContentFeatureBatchKV(options.ContentFeatureBatchKV)
		if err != nil {
			log.Fatalf(context.Background(), "get content feature batch-kv: %v", err)
		}

		return itemfeature.NewItemFeatureLogic(name, config, contentFeatureKV)
	})
	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&itemredisfeature.ItemRedisFeature{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error ItemRedisFeature : %v %s", err, options.Redis)
		}
		if err != nil {
			log.Fatalf(context.Background(), "ai service init err : %v", err)
		}

		return itemredisfeature.NewItemRedisFeature(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&itemredisfeature.ConceptWord{}, func(name string, config map[string]string) interface{} {
		rpcOpt := option.Service{
			RPC: option.RPC{
				Target:  "tag-core-grpc-service",
				Timeout: 10000,
			},
		}
		aiServiceOpt := option.Resource[option.Service]{
			Name:    "tagService",
			Driver:  "grpc",
			Options: rpcOpt,
		}
		service, err := r.newAITagService(aiServiceOpt)
		if err != nil {
			log.Fatalf(context.Background(), "ai service init err : %v", err)
		}
		return itemredisfeature.NewConceptWord(name, config, service)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&itemredisfeature.ItemAvgScore{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error ItemAvgScore : %v %s", err, options.Redis)
		}
		return itemredisfeature.NewItemAvgScore(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&usereffectseq.UserEffectSeq{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UserEffectSeq : %v %s", err, options.Redis)
		}
		return usereffectseq.NewUserEffectSeq(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&usereffectseq.ParseUserEffectSeq{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UserEffectSeq : %v %s", err, options.Redis)
		}
		return usereffectseq.NewParseUserEffectSeq(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&crossfeature.CrossFeature{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return crossfeature.NewCrossFeature(name, config, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userredisfeature.UserFrequency{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 161 : %v %s", err, options.Redis)
		}
		return userredisfeature.NewUserFrequency(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userredisfeature.UeFeed{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UeFeed : %v %s", err, options.Redis)
		}
		return userredisfeature.NewUeFeed(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userredisfeature.UserLastCreatives{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UserLastCreatives : %v %s", err, options.Redis)
		}
		return userredisfeature.NewUserLastCreatives(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userredisfeature.UserStatisFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UserStatisFeature : %v %s", err, options.Redis)
		}
		return userredisfeature.NewUserStatisFeature(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fill.SetScoreAvg{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error SetScoreAvg : %v %s", err, options.Redis)
		}
		return fill.NewSetScoreAvg(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&userredisfeature.UserGameFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error UserGameFeature : %v %s", err, options.Redis)
		}
		return userredisfeature.NewUserGameFeature(name, config, redisClient, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&itemtagfeature.ItemTagFeatureLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		contentFeatureKV, err := r.getContentTagBatchKV(options.ContentTagBatchKV)
		if err != nil {
			log.Fatalf(context.Background(), "get content tag feature batch-kv: %v", err)
		}

		return itemtagfeature.New(name, config, contentFeatureKV)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&predict.PredictLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		service, err := r.getPredictService(options.PredictService)
		if err != nil {
			log.Fatalf(context.Background(), "get predict service: %v", err)
		}

		return predict.NewPredictLogic(name, config, service, options.PredictType, options.ModelName, options.Target)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&featurelog.FeatureLogLogic{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		kv, err := r.getLogKV(options.LogKV)
		if err != nil {
			log.Fatalf(context.Background(), "get predict service: %v", err)
		}
		return featurelog.NewFeatureLogLogic(name, config, kv, options.LogPercent)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fill.ResponseLogic{}, func(name string, config map[string]string) interface{} {
		return fill.NewResponseLogic(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&getbf.GetBF{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 161 : %v %s", err, options.Redis)
		}
		return getbf.NewGetBF(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&getbf.GetEcpcFactor{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 161 : %v %s", err, options.Redis)
		}
		return getbf.NewGetEcpcFactor(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fill.ScoreCalibration{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error ScoreCalibration : %v %s", err, options.Redis)
		}
		return fill.NewScoreCalibration(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fill.CalcEcpm{}, func(name string, config map[string]string) interface{} {
		return fill.NewCalcEcpm(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&fill.CalcEcpmLeague{}, func(name string, config map[string]string) interface{} {
		return fill.NewCalcEcpmLeague(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.AdjustCostRatio{}, func(name string, config map[string]string) interface{} {
		return rerank.NewAdjustCostRatio(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.ActivateFilter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 185: %v %s", err, options.Redis)
		}
		return rerank.NewActivateFilter(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.InsertScore{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error InsertScore: %v %s", err, options.Redis)
		}
		return rerank.NewInsertScore(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&get5311avg.Get5311Avg{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error Get5311Avg: %v %s", err, options.Redis)
		}
		return get5311avg.NewGet5311Avg(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.Five311Disturb{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error Five311Disturb: %v %s", err, options.Redis)
		}
		return rerank.NewFive311Disturb(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.ProductNameFreFilter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewProductNameFreFilter(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.ProductNameFreFilterSp{}, func(name string, config map[string]string) interface{} {

		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "NewProductNameFreFilterSp init redisClient error UserEffectSeq : %v %s", err, options.Redis)
		}
		return rerank.NewProductNameFreFilterSp(name, config, redisClient, options.OneHourThresh, options.ThreeHourThresh, options.SixHourThresh)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.PeopleBoost{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "PeopleBoost init redisClient error: %v %s", err, options.Redis)
		}
		return rerank.NewPeopleBoost(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.DiversityBoost{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewDiversityBoost(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.DoFilter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewDoFilter(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&p2.CostTypeSplitter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return p2.NewCostTypeSplitter(name, config, options.CostTypeGroup)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&p2.FlatMerger{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return p2.NewFlatMerger(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&setredis.SetRedis{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "SetRedis init redisClient error: %v %s", err, options.Redis)
		}
		return setredis.NewSetRedis(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.FreSuppress{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewFreSuppress(name, config, options.ActionType)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.NightCostDiscount{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewNightCostDiscount(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.InstallBoost{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "InstallBoost init redisClient error: %v %s", err, options.Redis)
		}
		return rerank.NewInstallBoost(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.KuaishouFilter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "KuaishouFilter init redisClient error: %v %s", err, options.Redis)
		}
		return rerank.NewKuaishouFilter(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.KuaishouTime{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "KuaishouFilter init redisClient error: %v %s", err, options.Redis)
		}
		return rerank.NewKuaishouTime(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&rerank.AvgDisturbance{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		return rerank.NewAvgDisturbance(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&getcostratio.GetCostRatio{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 185: %v %s", err, options.Redis)
		}
		return getcostratio.NewGetCostRatio(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&usercorefeature.UserCoreFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		service, err := r.getUserCoreService(options.UserCoreService)
		if err != nil {
			log.Fatalf(context.Background(), "init UserServiceClient error %v %s", err, options.Redis)
		}
		return usercorefeature.NewUserCoreFeature(name, config, service)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&followtopicfeature.FollowTopicFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		service, err := r.getFollowService(options.FollowService)
		if err != nil {
			log.Fatalf(context.Background(), "init FollowService error %v %s", err, options.FollowService)
		}
		return followtopicfeature.NewFollowTopicFeature(name, config, service)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&horizontalvideoinfo.HorizontalVideoInfo{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		kv, err := r.getVideoKV(options.VideoKV)
		if err != nil {
			log.Fatalf(context.Background(), "init VideoService error %v %s", err, options.VideoService)
		}
		return horizontalvideoinfo.NewHorizontalVideoInfo(name, config, kv)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&dumpfeature.DumpFeatureV2{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}
		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error DumpFeature: %v %s", err, options.Redis)
		}

		return dumpfeature.NewDumpFeatureV2(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&empty.Empty{}, func(name string, config map[string]string) interface{} {
		return empty.NewEmpty(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&genfeature.GenItemFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		return genfeature.NewGenItemFeature(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&genfeature.GenUserFeature{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		return genfeature.NewGenUserFeature(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&genfeature.GenUserFeatureEffectLeague{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		return genfeature.NewGenUserFeatureEffectLeague(name, config)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&coldstartzero.ColdStartZeroGetter{}, func(name string, config map[string]string) interface{} {
		var options option.Logic
		if err := unmarshal(config, &options); err != nil {
			log.Fatalf(context.Background(), "decode logic config: %v", err)
		}

		redisClient, err := r.getRedis(options.Redis)
		if err != nil {
			log.Fatalf(context.Background(), "init redisClient error 190 : %v %s", err, options.Redis)
		}
		return coldstartzero.NewColdStartZeroGetter(name, config, redisClient)
	})

	logic_store.PutLogic[modelContext.Context, modelUser.User, modelItem.Item](&coldstartzero.ColdStartZeroRerank{}, func(name string, config map[string]string) interface{} {
		return coldstartzero.NewColdStartZeroRerank(name, config)
	})
}

func unmarshal(src any, dst any) error {
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: decodeHook,
		Result:     dst,
		TagName:    "",
	})
	if err != nil {
		return err
	}

	return decoder.Decode(src)
}

func decodeHook(src reflect.Type, dst reflect.Type, data interface{}) (interface{}, error) {
	if src.Kind() != reflect.String {
		return data, nil
	}

	switch dst.Kind() {
	case reflect.Int:
		return strconv.Atoi(data.(string))
	case reflect.Struct, reflect.Array, reflect.Map:

		i := reflect.New(dst).Interface()

		return i, json.Unmarshal([]byte(data.(string)), i)
	default:
		return data, nil
	}
}
