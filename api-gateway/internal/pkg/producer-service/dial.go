package producerservice

import (
	"api-gateway/config"
	"fmt"

	pb "api-gateway/genproto/sendpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)


func DialWithProducerService(cfg config.Config) (*pb.ProducerServiceClient, error) {

	target := fmt.Sprintf("%s:%s", cfg.ProducerService.Host, cfg.ProducerService.Port)
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	clientService := pb.NewProducerServiceClient(conn)
	return &clientService, nil
}
