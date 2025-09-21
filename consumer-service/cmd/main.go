package main

import (
	"log"
	"consumer-service/config"
	initConsumer "consumer-service/internal/pkg/init"
	consume "consumer-service/internal/consume"
	consumerService "consumer-service/internal/service"
	rpc "consumer-service/internal/pkg/register-service"
)

func main() {

	cfg, err := config.Load(".")
	if err != nil {
		log.Fatal(err)
	}
	consumer, err := initConsumer.NewConsumerInit(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Consumer is ready to consume !")
	ipro := consume.NewConsumerInit(consumer)
	service := consumerService.NewService(ipro)
	
	r := rpc.NewGrpcService(service)

	log.Printf("Consumer-service running on :%s\n", cfg.ConsumerServicePort)
	if err := r.RUN(cfg); err != nil {
		log.Fatal(err)
	}
}