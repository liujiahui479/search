package incrementkafka

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/datatransfer"
	zplusindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/zplusIndex"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	uuid "github.com/satori/go.uuid"
)

const (
	AdFullEnd = "AD_FULL_END"
)

const (
	kafkaMsgCount = "maga.zhiplus.index.kafka_msg.%s.receive.count"
	endMsgCount   = "maga.zhiplus.index.end_msg.%s.receive.count"
)

type IncrementKafka struct {
	KafkaConn  kafka.Consumer `inject:"kafkaConsumer"`
	dataModel  *zplusindex.ZplusIndexData
	reloadFunc func(ctx context.Context)
	groupID    string
}

func NewIncrementKafka(ctx context.Context, kafkaConn kafka.Consumer, dataModel *zplusindex.ZplusIndexData, groupID string, reloadFunc func(ctx context.Context)) *IncrementKafka {
	consumer := &IncrementKafka{
		KafkaConn:  kafkaConn,
		dataModel:  dataModel,
		groupID:    groupID,
		reloadFunc: reloadFunc,
	}
	return consumer
}

func NewKafkaConn(ctx context.Context, topic string) (kafka.Consumer, string, error) {
	groupID := uuid.NewV4().String()
	discovery := kafka.NewDiscovery()

	const maxRetries = 3
	var KafkaConsumer kafka.Consumer
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		KafkaConsumer, err = discovery.ConsumerWithOptions(ctx, []string{topic}, groupID, kafka.DefaultConsumerOptions())
		if err == nil {
			log.Infof(ctx, "NewIncrementKafka connected...groupID %v ", groupID)
			break
		}

		log.Errorf(ctx, "Attempt %d: discovery.ConsumerWithOptions failed: %+v", attempt, err)

		time.Sleep(time.Second * time.Duration(attempt))
	}
	return KafkaConsumer, groupID, err
}

func (r *IncrementKafka) AsyncUpdateCacheByKafka(ctx context.Context) {
	defer func() {

		if p := recover(); p != nil {
			log.Errorf(ctx, "AsyncUpdateCacheByKafka recovered panic: %v\n%s", p, debug.Stack())
		}
		log.Infof(ctx, "AsyncUpdateCacheByKafka exiting gracefully...groupID %v", r.groupID)
		_ = r.KafkaConn.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			log.Infof(ctx, "AsyncUpdateCacheByKafka: context cancelled, stopping...")
			return
		default:
			if rawMsg := r.poll(ctx); len(rawMsg) != 0 {
				statsd.Increment(fmt.Sprintf(kafkaMsgCount, r.groupID))

				if r.fullEnd(ctx, rawMsg) {
					continue
				}

				if cpData, err := datatransfer.SingleMsgProcess(ctx, rawMsg, false); err == nil {
					r.dataModel.UpdateIndex(cpData)
				} else {
					log.Errorf(ctx, "cache: creative info parse error [%s] rawMsg:%s", err.Error(), rawMsg)
				}
			}
		}
	}
}

func (r *IncrementKafka) poll(ctx context.Context) []byte {
	select {
	case msg := <-r.KafkaConn.Messages():
		if msg != nil {
			return msg.Value
		}
	case <-ctx.Done():
		return nil
	case <-time.After(50 * time.Millisecond):

	}
	return nil
}

func (r *IncrementKafka) GetKafkaConn(ctx context.Context) kafka.Consumer {
	return r.KafkaConn
}

func (r *IncrementKafka) ResetKafkaConsumer(ctx context.Context, dataModel *zplusindex.ZplusIndexData, consumer kafka.Consumer, groupID string) {
	r.dataModel = dataModel
	r.groupID = groupID
	r.KafkaConn = consumer
}

func (r *IncrementKafka) fullEnd(ctx context.Context, rawMsg []byte) bool {

	data := &struct {
		MsgType string `json:"msg_type"`
		MsgId   int64  `json:"msg_id"`
		MsgTime int64  `json:"msg_time"`
	}{}

	if err := json.Unmarshal([]byte(rawMsg), data); err != nil {
		log.Errorf(ctx, "Invalid message format: %v", err)
		return false
	}

	if data.MsgType == AdFullEnd && r.reloadFunc != nil {
		statsd.Increment(fmt.Sprintf(endMsgCount, r.groupID))
		log.Infof(ctx, "Received AD_FULL_END message, triggering reload...")
		go r.reloadFunc(ctx)
		return true
	}

	return false
}
