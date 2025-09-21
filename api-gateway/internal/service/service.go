package service

import (
	pbConsumer "api-gateway/genproto/getpb"
	pbProducer "api-gateway/genproto/sendpb"
	"context"
	"log"
)

type ServiceRepoClient struct {
	producerClient pbProducer.ProducerServiceClient
	consumerClient pbConsumer.ConsumerServiceClient
}

func NewServiceRepoClient(
	conn1 *pbProducer.ProducerServiceClient, 
	conn2 *pbConsumer.ConsumerServiceClient,
) *ServiceRepoClient {
	return &ServiceRepoClient{
		producerClient: *conn1,
		consumerClient: *conn2,
	}
}

//Producer method 
func(s *ServiceRepoClient) SendNotification(
	ctx context.Context, 
	req *pbProducer.Request,
) (*pbProducer.Response, error) {
	log.Println("Sending request to producer-service..")
	return s.producerClient.SendNotification(ctx, req)
}

//Concumer method
func(s *ServiceRepoClient) GetNotifications(
	ctx context.Context, 
	req *pbConsumer.GetNotificationsRequest,
) (pbConsumer.ConsumerService_GetNotificationsClient, error) {
	log.Println("Sending request to consumer-service..")
	return s.consumerClient.GetNotifications(ctx, req)
}