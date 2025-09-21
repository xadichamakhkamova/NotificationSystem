package init

import (
	"fmt"
	"producer-service/config"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	Client *kgo.Client
	Topic  string
}

func NewProducerInit(cfg *config.Config) (*Producer, error) {

	address := fmt.Sprintf("%s:%s", cfg.Kafka.Host, cfg.Kafka.Port)
	client, err := kgo.NewClient(
		kgo.SeedBrokers(address),
		kgo.AllowAutoTopicCreation(),
	)
	if err != nil {
		return nil, err
	}
	return &Producer{
		Client: client, 
		Topic: cfg.Kafka.Topic,
	}, nil
}
