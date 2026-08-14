package recalldeliverdb

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	json "github.com/bytedance/sonic"
	uuid "github.com/satori/go.uuid"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	recallDeliverTopic  = "data.content-deliver-index.recall-deliver-info"
	metricKafkaMsgCount = "maga.zplus.recall_deliver.kafka.msg.count"
	metricKafkaErrCount = "maga.zplus.recall_deliver.kafka.err.count"
)

type KafkaConsumer struct {
	consumer kafka.Consumer
	cache    *RecallDeliverCache
}

func NewKafkaConsumer(ctx context.Context, cache *RecallDeliverCache) (*KafkaConsumer, error) {
	groupID := uuid.NewV4().String()
	discovery := kafka.NewDiscovery()

	var conn kafka.Consumer
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		conn, err = discovery.ConsumerWithOptions(ctx, []string{recallDeliverTopic}, groupID, kafka.DefaultConsumerOptions())
		if err == nil {
			log.Infof(ctx, "[recalldeliverdb] kafka consumer connected, groupID=%s", groupID)
			break
		}
		log.Errorf(ctx, "[recalldeliverdb] kafka connect attempt %d fail: %v", attempt, err)
		time.Sleep(time.Second * time.Duration(attempt))
	}
	if err != nil {
		return nil, fmt.Errorf("recalldeliverdb: kafka connect failed: %w", err)
	}
	return &KafkaConsumer{consumer: conn, cache: cache}, nil
}

func (c *KafkaConsumer) Receive(ctx context.Context) {
	defer func() {
		if p := recover(); p != nil {
			log.Errorf(ctx, "[recalldeliverdb] kafka consumer panic: %v\n%s", p, debug.Stack())
		}
		_ = c.consumer.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg := c.poll(ctx)
			if len(msg) == 0 {
				continue
			}
			statsd.Increment(metricKafkaMsgCount)
			if err := c.handleMsg(ctx, msg); err != nil {
				statsd.Increment(metricKafkaErrCount)
				log.Errorf(ctx, "[recalldeliverdb] handleMsg fail: %v, raw=%s", err, msg)
			}
		}
	}
}

func (c *KafkaConsumer) poll(ctx context.Context) []byte {
	select {
	case msg := <-c.consumer.Messages():
		if msg != nil {
			return msg.Value
		}
	case <-ctx.Done():
	case <-time.After(50 * time.Millisecond):
	}
	return nil
}

func (c *KafkaConsumer) handleMsg(_ context.Context, raw []byte) error {
	var d RecallDeliverData
	if err := json.Unmarshal(raw, &d); err != nil {
		return err
	}

	local := c.cache.Get(d.CreativeID)
	if local != nil && local.Version >= d.Version {
		return nil
	}
	c.cache.Set(d.CreativeID, &d)
	return nil
}
