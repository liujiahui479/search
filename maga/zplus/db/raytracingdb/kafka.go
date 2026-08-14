package raytracingdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/kafka"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type KafkaKV struct {
	Producer kafka.Producer `inject:"kafkaProducer"`
}

func NewKafkaKV(producer kafka.Producer) *KafkaKV {
	return &KafkaKV{Producer: producer}
}

func (s *KafkaKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func (s *KafkaKV) Get(ctx context.Context, requestID string) (*zplusContext.RayTracing, error) {
	return nil, db.ErrNotFound
}

func (s *KafkaKV) Set(ctx context.Context, requestID string, tracing *zplusContext.RayTracing) error {
	data, err := json.Marshal(tracing)
	if err != nil {
		return fmt.Errorf("marshal tracing: %w", err)
	}

	return s.Producer.AsyncSend(ctx, &kafka.ProducerMessage{Value: data})
}

func (s *KafkaKV) Del(ctx context.Context, requestID string) error {
	return nil
}
