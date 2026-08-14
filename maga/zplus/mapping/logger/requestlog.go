package logger

import (
	"context"
	"fmt"
	"time"

	apollo "git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/go/base/kafka"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
)

type RequestLogger struct {
	*mapping.Paginator

	fieldMap map[string]map[string]string

	Kafka kafka.Producer `inject:"kafkaProducer"`

	logApolloKV db.KV[string, map[string]map[string]string]

	RequestApolloKey string `inject:"LabApolloKey"`
}

func (r *RequestLogger) InitLogic(name string, config map[string]string) (any, error) {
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

func NewRequestLogger(
	name string,
	config map[string]string,
	fieldMap map[string]map[string]string,
	kafka kafka.Producer,
	logApolloKV db.KV[string, map[string]map[string]string],
	requestApolloKey string,
) *RequestLogger {
	res := &RequestLogger{
		Paginator:        mapping.NewPaginator(name, config),
		fieldMap:         fieldMap,
		Kafka:            kafka,
		logApolloKV:      logApolloKV,
		RequestApolloKey: requestApolloKey,
	}
	res.Func = res.log
	return res
}

//nolint:contextcheck
func (r *RequestLogger) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if r.logApolloKV != nil {
		r.fieldMap = r.getFieldMap(ctx)
	}

	contextCache := NewContextCache(requestCtx)
	userCache := NewUserCache(user)
	logMsg := make(map[string]string, 128)

	ContextBuildString(contextCache, r.fieldMap, logMsg)
	UserBuildString(userCache, r.fieldMap, logMsg)

	msg, err := json.Marshal(logMsg)
	if err != nil {
		return nil, fmt.Errorf("[FillRequestLogByReflect] logMsg json err: %w", err)
	}

	err = r.Kafka.AsyncSend(newCtx, &kafka.ProducerMessage{Value: msg})
	if err != nil {
		return items, err
	}

	return items, nil
}

func (r *RequestLogger) getFieldMap(ctx context.Context) map[string]map[string]string {
	fieldsPath, err := r.logApolloKV.Get(ctx, r.RequestApolloKey)
	if fieldsPath == nil || err != nil {
		return make(map[string]map[string]string)
	}
	return fieldsPath
}
