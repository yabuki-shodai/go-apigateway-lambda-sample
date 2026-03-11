package handler

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

func (h *UserHandler) ListUsers(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	users, err := h.service.ListUsers(ctx)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to fetch users"}`), nil
	}

	body, err := json.Marshal(users)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to encode users"}`), nil
	}

	return jsonResponse(200, string(body)), nil
}
