package router

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
)

type BookRoutes interface {
	GetBook(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
	ListBooks(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
	CreateBook(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
}

type BookRouter struct {
	handler BookRoutes
}

func NewBookRouter(handler BookRoutes) *BookRouter {
	return &BookRouter{handler: handler}
}

func (r *BookRouter) Router(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch {
	// api/book/{bookId}にGETリクエストが来た場合
	case req.RequestContext.HTTP.Method == "GET" && req.PathParameters["bookId"] != "":
		return r.handler.GetBook(ctx, req)
	// api/bookにGETリクエストが来た場合
	case req.RequestContext.HTTP.Method == "GET":
		return r.handler.ListBooks(ctx, req)
	// api/bookにPOSTリクエストが来た場合
	case req.RequestContext.HTTP.Method == "POST":
		return r.handler.CreateBook(ctx, req)
	// それ以外のリクエストは405を返す
	default:
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 404,
			Body:       `{"message":"not found"}`,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
		}, nil
	}
}
