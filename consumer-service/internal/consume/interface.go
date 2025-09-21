package consume

import (
	pb "consumer-service/genproto/getpb"
)

type IConsumerInit interface {
	GetNotifications() ([]*pb.Orders, error)
	Close() error
}
