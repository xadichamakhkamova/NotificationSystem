package handler

import (
	service "api-gateway/internal/service"
)

type HandlerST struct {
	Service *service.ServiceRepoClient
}

func NewHandlerST(service *service.ServiceRepoClient) *HandlerST {
	return &HandlerST{
		Service: service,
	}
}