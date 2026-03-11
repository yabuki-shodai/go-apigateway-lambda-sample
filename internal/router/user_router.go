package router

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
)

type UserRoutes interface {
	GetUser(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
	ListUsers(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
	CreateUser(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)
}

type UserRouter struct {
	handler UserRoutes
}

func NewUserRouter(handler UserRoutes) *UserRouter {
	return &UserRouter{handler: handler}
}

func (r *UserRouter) Router(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch {
	case req.RequestContext.HTTP.Method == "GET" && req.PathParameters["userId"] != "":
		return r.handler.GetUser(ctx, req)
	case req.RequestContext.HTTP.Method == "GET":
		return r.handler.ListUsers(ctx, req)
	case req.RequestContext.HTTP.Method == "POST":
		return r.handler.CreateUser(ctx, req)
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
