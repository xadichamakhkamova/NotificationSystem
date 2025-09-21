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
	ConsumerServiceHost string
	ConsumerServicePort string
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
		ConsumerServiceHost: conf.GetString("CONSUMERSERVICE_HOST"),
		ConsumerServicePort: conf.GetString("CONSUMERSERVICE_PORT"),
	}

	if cfg.ConsumerServiceHost == "" || cfg.ConsumerServicePort == "" || cfg.Kafka.Host == "" || cfg.Kafka.Port == "" {
		return nil, errors.New("error while reading .env")
	}
	return &cfg, nil
}
