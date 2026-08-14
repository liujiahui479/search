package logger

import (
	"context"
	"encoding/json"
	"time"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	apollo "git.in.zhihu.com/go/cafe/config"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RankLogger struct {
	*mapping.Paginator

	fieldMap map[string]map[string]string

	KafkaClient kafka.Producer `inject:"kafkaProducer"`

	logApolloKV db.KV[string, map[string]map[string]string]

	RankApolloKey string `inject:"LabApolloKey"`
}

func NewRankLogger(
	name string,
	config map[string]string,
	kclient kafka.Producer,
	logApolloKV db.KV[string, map[string]map[string]string],
	apolloKey string,
) *RankLogger {
	r := &RankLogger{
		Paginator:     mapping.NewPaginator(name, config),
		KafkaClient:   kclient,
		logApolloKV:   logApolloKV,
		RankApolloKey: apolloKey,
	}

	r.Func = r.log

	return r
}

func (r *RankLogger) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.log

	logApolloKV, err := genericdb.NewApolloKV(apollo.DefaultNamespace,
		func(bytes []byte) (map[string]map[string]string, error) {
			if string(bytes) == "" {
				return map[string]map[string]string{}, nil
			}
			cnf := make(map[string]map[string]string, 8)
			err := json.Unmarshal(bytes, &cnf)
			return cnf, err
		})
	if err != nil {
		return nil, err
	}
	r.logApolloKV = logApolloKV
	return r, nil
}

func (r *RankLogger) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if r.logApolloKV != nil {
		r.fieldMap = r.getFieldMap(ctx)
	}

	contextCache := NewContextCache(requestCtx)
	userCache := NewUserCache(user)
	bizContext := zplusContext.ZplusContext3(requestCtx)

	for _, item := range bizContext.Internal.PredictItems {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.FilterReason == "" {
			bizItem.FilterReason = "OK"
		}
		bizItem.FillPredictInfo(newCtx)
		bizItem.FillPreRankPredictInfo(newCtx)
		bizItem.FillStrategyInfo(newCtx)
		bizItem.FillSearchInfo(newCtx)

		logMsg := make(map[string]string, 128)
		itemCache := NewItemCache(item)

		ContextBuildString(contextCache, r.fieldMap, logMsg)
		UserBuildString(userCache, r.fieldMap, logMsg)
		ItemBuildString(itemCache, r.fieldMap, logMsg)

		msg, err := json.Marshal(logMsg)
		if err != nil {
			log.Errorf(newCtx, "[FillRankLogByReflect] json msg err: %+v", err)
			continue
		}

		err = r.KafkaClient.AsyncSend(newCtx, &kafka.ProducerMessage{Value: msg})
		if err != nil {
			log.Errorf(newCtx, "[FillRankLogByReflect] send msg kafka err: %+v", err)
			continue
		}
	}

	return items, nil
}

func (r *RankLogger) getFieldMap(ctx context.Context) map[string]map[string]string {
	fieldsPath, err := r.logApolloKV.Get(ctx, r.RankApolloKey)
	if fieldsPath == nil || err != nil {
		return make(map[string]map[string]string)
	}
	return fieldsPath
}
