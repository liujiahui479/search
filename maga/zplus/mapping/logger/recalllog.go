package logger

import (
	"context"
	"encoding/json"
	"math/rand"
	"strconv"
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

// @TYPE: fill
type RecallLogger struct {
	*mapping.Paginator

	fieldMap map[string]map[string]string

	KafkaClient kafka.Producer `inject:"kafkaProducer"`

	logApolloKV db.KV[string, map[string]map[string]string]

	RecallApolloKey string `inject:"LabApolloKey"`

	Ratio float64 `inject:"ratio"`
}

func NewRecallLogger(
	name string,
	config map[string]string,
	kclient kafka.Producer,
	logApolloKV db.KV[string, map[string]map[string]string],
	apolloKey string,
) *RecallLogger {
	ratio, _ := strconv.ParseFloat(config["ratio"], 64)
	r := &RecallLogger{
		Paginator:       mapping.NewPaginator(name, config),
		KafkaClient:     kclient,
		logApolloKV:     logApolloKV,
		RecallApolloKey: apolloKey,
		Ratio:           ratio,
	}

	r.Func = r.log

	return r
}

func (r *RecallLogger) InitLogic(name string, config map[string]string) (any, error) {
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

func (r *RecallLogger) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if rand.Float64() > r.Ratio {
		return items, nil
	}

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if r.logApolloKV != nil {
		r.fieldMap = r.getFieldMap(ctx)
	}

	contextCache := NewContextCache(requestCtx)
	userCache := NewUserCache(user)

	bizContext := zplusContext.ZplusContext3(requestCtx)
	for _, item := range bizContext.Internal.RecallItems {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.FilterReason == "" {
			bizItem.FilterReason = "OK"
		}
		bizItem.FillSearchInfo(newCtx)

		logMsg := make(map[string]interface{}, 128)
		itemCache := NewItemCache(item)

		ContextBuildInterface(contextCache, r.fieldMap, logMsg)
		UserBuildInterface(userCache, r.fieldMap, logMsg)
		ItemBuildInterface(itemCache, r.fieldMap, logMsg)

		msg, err := json.Marshal(logMsg)
		if err != nil {
			log.Errorf(newCtx, "[FillRecallLogByReflect] json msg err: %+v", err)
			continue
		}

		err = r.KafkaClient.AsyncSend(newCtx, &kafka.ProducerMessage{Value: msg})
		if err != nil {
			log.Errorf(newCtx, "[FillRecallLogByReflect] send msg kafka err: %+v", err)
			continue
		}
	}

	return items, nil
}

func (r *RecallLogger) getFieldMap(ctx context.Context) map[string]map[string]string {
	fieldsPath, err := r.logApolloKV.Get(ctx, r.RecallApolloKey)
	if fieldsPath == nil || err != nil {
		return make(map[string]map[string]string)
	}
	return fieldsPath
}
