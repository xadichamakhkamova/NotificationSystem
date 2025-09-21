package init

import (
	"consumer-service/config"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Consumer struct {
	Client *kgo.Client
	Topic  string
}

func NewConsumerInit(cfg *config.Config) (*Consumer, error) {

	address := fmt.Sprintf("%s:%s", cfg.Kafka.Host, cfg.Kafka.Port)
	client, err := kgo.NewClient(
		kgo.SeedBrokers(address),
		kgo.ConsumeTopics(cfg.Kafka.Topic),
	)
	if err != nil {
		return nil, err
	}
	return &Consumer{
		Client: client, 
		Topic: cfg.Kafka.Topic,
	}, nil
}
