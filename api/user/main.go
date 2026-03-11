package main

import (
	"go-terraform-api/internal/handler"
	"go-terraform-api/internal/repository"
	"go-terraform-api/internal/router"
	"go-terraform-api/internal/service"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)
	r := router.NewUserRouter(h)

	lambda.Start(r.Router)
}
