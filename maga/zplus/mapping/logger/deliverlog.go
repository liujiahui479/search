package logger

import (
	"context"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	apollo "git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
)

type DeliverLogger struct {
	*mapping.Paginator

	fieldMap map[string]map[string]string

	KafkaClient kafka.Producer `inject:"kafkaProducer"`

	logApolloKV db.KV[string, map[string]map[string]string]

	DeliverApolloKey string `inject:"LabApolloKey"`
}

func NewDeliverLogger(
	name string,
	config map[string]string,
	kclient kafka.Producer,
	logApolloKV db.KV[string, map[string]map[string]string],
	deliverApolloKey string,
) *DeliverLogger {
	res := &DeliverLogger{
		Paginator:        mapping.NewPaginator(name, config),
		KafkaClient:      kclient,
		logApolloKV:      logApolloKV,
		DeliverApolloKey: deliverApolloKey,
	}
	res.Func = res.log
	return res
}

func (r *DeliverLogger) InitLogic(name string, config map[string]string) (any, error) {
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

//nolint:contextcheck
func (r *DeliverLogger) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if r.logApolloKV != nil {
		r.fieldMap = r.getFieldMap(ctx)
	}

	contextCache := NewContextCache(requestCtx)
	userCache := NewUserCache(user)

	for _, item := range items {
		logMsg := make(map[string]string, 128)
		itemCache := NewItemCache(item)

		ContextBuildString(contextCache, r.fieldMap, logMsg)
		UserBuildString(userCache, r.fieldMap, logMsg)
		ItemBuildString(itemCache, r.fieldMap, logMsg)

		msg, err := json.Marshal(logMsg)
		if err != nil {
			log.Errorf(newCtx, "[FillDeliverLogByReflect] json msg err: %+v", err)
			continue
		}
		err = r.KafkaClient.AsyncSend(newCtx, &kafka.ProducerMessage{Value: msg})
		if err != nil {
			log.Errorf(newCtx, "[FillDeliverLogByReflect] send msg kafka err: %+v", err)
			continue
		}
	}

	return items, nil
}

func (r *DeliverLogger) getFieldMap(ctx context.Context) map[string]map[string]string {
	fieldsPath, err := r.logApolloKV.Get(ctx, r.DeliverApolloKey)
	if fieldsPath == nil || err != nil {
		return make(map[string]map[string]string)
	}
	return fieldsPath
}
