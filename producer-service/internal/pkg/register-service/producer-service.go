package service

import (
	"fmt"
	"net"
	"producer-service/config"
	pb "producer-service/genproto/sendpb"
	service "producer-service/internal/service"

	"google.golang.org/grpc"
)

type Service struct {
	ProducerService *service.Service
}

func NewGrpcService(producerService *service.Service) *Service {
	return &Service{
		ProducerService: producerService,
	}
}

func (srv *Service) RUN(cfg *config.Config) error {

	address := fmt.Sprintf(":%s", cfg.ProducerServicePort)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	pb.RegisterProducerServiceServer(grpcServer, srv.ProducerService)

	if err := grpcServer.Serve(listener); err != nil {
		return err
	}
	return nil
}
