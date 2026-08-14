package producer

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/kafka"
)

type KafkaProducer struct{}

func (p *KafkaProducer) GenerateResource(name string, config map[string]string) (any, error) {
	topic, ok := config["topic"]
	if !ok {
		return nil, fmt.Errorf("kafka: %v topic is required", name)
	}
	ctx := context.Background()
	kafkaProducer, err := kafka.NewDiscovery().Producer(ctx, topic)
	if err != nil {
		return nil, fmt.Errorf("discovery kafka %v producer: %w", name, err)
	}
	return kafkaProducer, nil
}
