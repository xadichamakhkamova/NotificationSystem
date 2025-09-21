package main

import (
	"log"
	"producer-service/config"
	initProducer "producer-service/internal/pkg/init"
	produce "producer-service/internal/produce"
	producerService "producer-service/internal/service"
	rpc "producer-service/internal/pkg/register-service"
)

func main() {

	cfg, err := config.Load(".")
	if err != nil {
		log.Fatal(err)
	}
	producer, err := initProducer.NewProducerInit(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Producer is ready to produce !")
	ipro := produce.NewProducerInit(producer)
	service := producerService.NewService(ipro)
	
	r := rpc.NewGrpcService(service)

	log.Printf("Producer-service running on :%s\n", cfg.ProducerServicePort)
	if err := r.RUN(cfg); err != nil {
		log.Fatal(err)
	}
}