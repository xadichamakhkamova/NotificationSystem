package handler

import (
	pb "api-gateway/genproto/getpb"
	"context"
	"io"
	"log"

	"github.com/gin-gonic/gin"
)

func (h *HandlerST) GetNotifications(c *gin.Context) {

	stream, err := h.Service.GetNotifications(context.Background(), &pb.GetNotificationsRequest{})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	resp := []*pb.Orders{}
	for {
		order, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		log.Println(order)
		resp = append(resp, order)
	}
	c.JSON(200, resp)
}
