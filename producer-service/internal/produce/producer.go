package produce

import (
	"context"
	"log"
	p "producer-service/internal/pkg/init"

	pb "producer-service/genproto/sendpb"

	"github.com/twmb/franz-go/pkg/kgo"
)

type ProducerInit struct {
	Producer *p.Producer
}

func NewProducerInit(producer *p.Producer) IProducerInit {
	return &ProducerInit{
		Producer: producer,
	}
}

func (p *ProducerInit) SendNotification(req *pb.Request) (*pb.Response, error) {

	log.Println("Producing new messages...")
	record := &kgo.Record{
		Topic: p.Producer.Topic,
		Key:   []byte(req.Key),
		Value: []byte(req.Message),
	}

	err := p.Producer.Client.ProduceSync(context.Background(), record).FirstErr()
	if err != nil {
		return nil, err
	}
	return &pb.Response{Message: "ok"}, nil
}

func (p *ProducerInit) Close() error {
	p.Producer.Client.Close()
	return nil
}
