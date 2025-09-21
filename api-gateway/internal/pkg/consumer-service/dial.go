package consumerservice

import (
	"api-gateway/config"
	"fmt"

	pb "api-gateway/genproto/getpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)


func DialWithConsumerService(cfg config.Config) (*pb.ConsumerServiceClient, error) {

	target := fmt.Sprintf("%s:%s", cfg.ConsumerService.Host, cfg.ConsumerService.Port)
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	clientService := pb.NewConsumerServiceClient(conn)
	return &clientService, nil
}
