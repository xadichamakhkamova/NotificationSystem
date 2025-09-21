package api

import (
	"api-gateway/api/handler"

	"github.com/Bekzodbekk/selfProtos/genproto/user"
	"github.com/gin-gonic/gin"
)

func NewGin(user user.UserServiceClient) *gin.Engine {
	r := gin.Default()
	
	hnd := handler.NewHandlers(user)
	r.POST("/user", hnd.CreateUser)
	r.PUT("/user/:id")
	r.DELETE("/user/:id")
	r.GET("/user")
	r.GET("/user/:id")

	return r
}
