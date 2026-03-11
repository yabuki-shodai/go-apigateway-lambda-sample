package handler

import "go-terraform-api/internal/service"

type BookHandler struct {
	service *service.BookService
}

func NewBookHandler(svc *service.BookService) *BookHandler {
	return &BookHandler{service: svc}
}
