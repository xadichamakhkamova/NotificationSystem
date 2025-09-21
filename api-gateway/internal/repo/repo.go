package repo

import (
	pbProducer "api-gateway/genproto/sendpb"
	pbConsumer "api-gateway/genproto/getpb"
)

type ServiceRepo interface {
	SendNotification(req *pbProducer.Request) (*pbProducer.Response, error)
	GetNotifications(req *pbConsumer.GetNotificationsRequest) (pbConsumer.ConsumerService_GetNotificationsClient, error)
}