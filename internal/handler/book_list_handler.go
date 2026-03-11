package handler

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/events"
)

func (h *BookHandler) ListBooks(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	books, err := h.service.ListBooks(ctx)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to fetch books"}`), nil
	}

	body, err := json.Marshal(books)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to encode books"}`), nil
	}

	return jsonResponse(200, string(body)), nil
}
