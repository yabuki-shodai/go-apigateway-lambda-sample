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
	svc := service.NewBookService(repo)
	h := handler.NewBookHandler(svc)
	r := router.NewBookRouter(h)

	lambda.Start(r.Router)
}
