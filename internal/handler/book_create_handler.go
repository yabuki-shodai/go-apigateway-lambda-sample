package handler

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
)

func (h *BookHandler) CreateBook(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return jsonResponse(200, `{"status":"ok"}`), nil
}
