package config

import (
	"errors"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type KafkaConfig struct {
	Host  string
	Port  string
	Topic string
}

type Config struct {
	Kafka               KafkaConfig
	ProducerServiceHost string
	ProducerServicePort string
}

func Load(path string) (*Config, error) {

	err := godotenv.Load(path + "/.env")
	if err != nil {
		return nil, err
	}

	conf := viper.New()
	conf.AutomaticEnv()

	cfg := Config{
		Kafka: KafkaConfig{
			Host:  conf.GetString("KAFKA_HOST"),
			Port:  conf.GetString("KAFKA_PORT"),
			Topic: conf.GetString("KAFKA_TOPIC"),
		},
		ProducerServiceHost: conf.GetString("PRODUCERSERVICE_HOST"),
		ProducerServicePort: conf.GetString("PRODUCERSERVICE_PORT"),
	}

	if cfg.ProducerServiceHost == "" || cfg.ProducerServicePort == "" || cfg.Kafka.Host == "" || cfg.Kafka.Port == "" {
		return nil, errors.New("error while reading .env")
	}
	return &cfg, nil
}
