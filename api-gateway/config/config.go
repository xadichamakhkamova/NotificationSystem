package config

import (
	"errors"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Service struct {
	Host string
	Port string
}

type Config struct {
	ProducerService Service
	ConsumerService Service
	ApiGateway      Service
}

func Load(path string) (*Config, error) {

	err := godotenv.Load(path + "/.env")
	if err != nil {
		return nil, err
	}

	conf := viper.New()
	conf.AutomaticEnv()

	cfg := Config{
		ProducerService: Service{
			Host: conf.GetString("PRODUCERSERVICE_HOST"),
			Port: conf.GetString("PRODUCERSERVICE_PORT"),
		},
		ConsumerService: Service{
			Host: conf.GetString("CONSUMERSERVICE_HOST"),
			Port: conf.GetString("CONSUMERSERVICE_PORT"),
		},
		ApiGateway: Service{
			Host: conf.GetString("APIGATEWAY_HOST"),
			Port: conf.GetString("APIGATEWAY_PORT"),
		},
	}

	if cfg.ProducerService.Host == "" || cfg.ProducerService.Port == "" || cfg.ApiGateway.Host == "" || cfg.ApiGateway.Port == "" {
		return nil, errors.New("error while reading .env")
	}
	return &cfg, nil
}
