package http

import (
	"api-gateway/internal/http/handler"
	service "api-gateway/internal/service"

	"github.com/gin-gonic/gin"
)

func NewGin(service *service.ServiceRepoClient) *gin.Engine {

	r := gin.Default()

	handler := handler.NewHandlerST(service)

	r.POST("/orders", handler.SendNotification)
	r.GET("/orders", handler.GetNotifications)
	
	return r
}