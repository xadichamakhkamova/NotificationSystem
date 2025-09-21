package produce

import (
	pb "producer-service/genproto/sendpb"
)

type IProducerInit interface {
	SendNotification(*pb.Request) (*pb.Response, error)
	Close() error
}
