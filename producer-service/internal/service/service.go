package service

import (
	"context"
	pb "producer-service/genproto/sendpb"
	"producer-service/internal/produce"
)

type Service struct {
	pb.UnimplementedProducerServiceServer
	Producer produce.IProducerInit
}

func NewService(producer produce.IProducerInit) *Service {
	return &Service{
		Producer: producer,
	}
}

func(s *Service) SendNotification(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	return s.Producer.SendNotification(req)
}