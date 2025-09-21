package consume

import (
	c "consumer-service/internal/pkg/init"
	"context"
	"fmt"
	"log"

	pb "consumer-service/genproto/getpb"

	"github.com/twmb/franz-go/pkg/kgo"
)

type ConsumerInit struct {
	Consumer *c.Consumer
}

func NewConsumerInit(consumer *c.Consumer) IConsumerInit {
	return &ConsumerInit{
		Consumer: consumer,
	}
}

func (c *ConsumerInit) GetNotifications() ([]*pb.Orders, error) {
	ctx := context.Background()
	log.Println("Consuming new messages...")
	orders := []*pb.Orders{}

	for {
		fetches := c.Consumer.Client.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			return nil, fmt.Errorf("error consuming messages: %v", errs)
		}

		fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
			for _, record := range partition.Records {
				order := pb.Orders{
					Key: string(record.Key),
					Message: string(record.Value),
				}
				orders = append(orders, &order)
			}
		})
		if len(orders) != 0 {
			return orders, nil
		}
	}
}

func (c *ConsumerInit) Close() error {
	c.Consumer.Client.Close()
	return nil
}
