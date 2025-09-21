package service

import (
	pb "consumer-service/genproto/getpb"
	"consumer-service/internal/consume"
	"fmt"
	"io"
)

type Service struct {
	pb.UnimplementedConsumerServiceServer
	Consumer consume.IConsumerInit
}

func NewService(consumer consume.IConsumerInit) *Service {
	return &Service{
		Consumer: consumer,
	}
}

func (s *Service) GetNotifications(req *pb.GetNotificationsRequest, stream pb.ConsumerService_GetNotificationsServer) error {
	
	resp, err := s.Consumer.GetNotifications()
	if err != nil {
		return err
	}
	for _, message := range resp {
		err := stream.Send(message)
		fmt.Printf("=> ")
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
	return nil
}
