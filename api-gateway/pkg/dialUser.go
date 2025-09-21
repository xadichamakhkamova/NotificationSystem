package pkg

import (
	"github.com/Bekzodbekk/selfProtos/genproto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func DialWithUserService() (*user.UserServiceClient, error) {

	conn, err := grpc.NewClient("localhost:8001", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	clientService := user.NewUserServiceClient(conn)
	return &clientService, nil
}
