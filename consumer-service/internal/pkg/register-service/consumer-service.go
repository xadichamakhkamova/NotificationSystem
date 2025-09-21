package registerservice

import (
	"fmt"
	"net"
	"consumer-service/config"
	pb "consumer-service/genproto/getpb"
	service "consumer-service/internal/service"

	"google.golang.org/grpc"
)

type Service struct {
	ConsumerService *service.Service
}

func NewGrpcService(consumerService *service.Service) *Service {
	return &Service{
		ConsumerService: consumerService,
	}
}

func (srv *Service) RUN(cfg *config.Config) error {

	address := fmt.Sprintf(":%s", cfg.ConsumerServicePort)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	pb.RegisterConsumerServiceServer(grpcServer, srv.ConsumerService)

	if err := grpcServer.Serve(listener); err != nil {
		return err
	}
	return nil
}
