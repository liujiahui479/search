package consumer

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/kafka"
	uuid "github.com/satori/go.uuid"
)

type KafkaConsumer struct {
	groupID string
}

func (p *KafkaConsumer) GenerateResource(name string, config map[string]string) (any, error) {
	topic, ok := config["topic"]
	if !ok {
		return nil, fmt.Errorf("kafka: %v topic is required", name)
	}
	var groupID string
	groupIDUseDefault, ok := config["group_id_use_default"]
	if !ok {
		return nil, fmt.Errorf("kafka: %v group_id_use_default is required", name)
	}

	groupIDUseDefaultBool, err := strconv.ParseBool(groupIDUseDefault)
	if err != nil {
		return nil, err
	}

	if groupIDUseDefaultBool {
		return kafka.NewDiscovery().Consumer(context.Background(), []string{topic})
	}

	if id, ok := config["group_id"]; ok {
		groupID = id
	} else {
		groupID = uuid.NewV4().String()
	}
	KafkaConsumer, err := kafka.NewDiscovery().ConsumerWithOptions(context.Background(), []string{topic}, groupID, kafka.DefaultConsumerOptions())
	if err != nil {
		return nil, fmt.Errorf("discovery kafka : %v consumer: %w", name, err)
	}
	return KafkaConsumer, nil
}
