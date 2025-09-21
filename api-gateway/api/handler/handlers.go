package handler

import (
	"github.com/Bekzodbekk/selfProtos/genproto/user"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	user.UserServiceClient
}

func NewHandlers(user user.UserServiceClient) *Handlers {
	return &Handlers{
		UserServiceClient: user,
	}
}

func (h *Handlers) CreateUser(ctx *gin.Context) {
	var user user.CreateUserRequest
	err := ctx.BindJSON(&user)
	if err != nil {
		ctx.JSON(400, err.Error())
		return
	}

	resp, err := h.UserServiceClient.CreateUser(ctx, &user)
	if err != nil {
		ctx.JSON(400, err.Error())
		return
	}

	ctx.JSON(200, resp)
}
