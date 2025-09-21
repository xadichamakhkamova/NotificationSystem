package main

import (
	"api-gateway/config"
	api "api-gateway/internal/http"
	consumerService "api-gateway/internal/pkg/consumer-service"
	producerService "api-gateway/internal/pkg/producer-service"
	service "api-gateway/internal/service"
	"fmt"
	"log"
)

func main() {

	cfg, err := config.Load(".")
	if err != nil {
		log.Fatal(err)
	}

	producerConn, err := producerService.DialWithProducerService(*cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Successfully connected to Producer-service !")
	consumerConn, err := consumerService.DialWithConsumerService(*cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Successfully connected to Consumer-service !")

	apiService := service.NewServiceRepoClient(producerConn, consumerConn)

	r := api.NewGin(apiService)
	addr := fmt.Sprintf(":%s", cfg.ApiGateway.Port)
	r.Run(addr)
}