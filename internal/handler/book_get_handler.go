package handler

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
)

func (h *BookHandler) GetBook(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	id, err := strconv.Atoi(req.PathParameters["bookId"])
	if err != nil {
		return jsonResponse(400, `{"message":"invalid book id"}`), nil
	}

	book, err := h.service.GetBookByID(ctx, id)
	if err != nil {
		return jsonResponse(404, `{"message":"book not found"}`), nil
	}

	body, err := json.Marshal(book)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to encode book"}`), nil
	}

	return jsonResponse(200, string(body)), nil
}
