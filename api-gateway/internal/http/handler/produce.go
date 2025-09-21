package handler

import (
	pb "api-gateway/genproto/sendpb"
	"context"

	"github.com/gin-gonic/gin"
)


func(h *HandlerST) SendNotification(c *gin.Context) {

	req := pb.Request{}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error":err.Error()})
		return
	}
	resp, err := h.Service.SendNotification(context.Background(), &req)
	if err != nil {
		c.JSON(500, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, resp)
}
