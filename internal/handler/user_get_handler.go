package handler

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
)

func (h *UserHandler) GetUser(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// パスパラメータからユーザーIDを取得
	id, err := strconv.Atoi(req.PathParameters["userId"])

	// ユーザーIDが無効な場合はエラーを返す
	if err != nil {
		return jsonResponse(400, `{"message":"invalid user id"}`), nil
	}

	// ユーザーIDに対応するユーザーを取得
	user, err := h.service.GetUserByID(ctx, id)
	if err != nil {
		return jsonResponse(404, `{"message":"user not found"}`), nil
	}

	// ユーザーをJSONにエンコード
	body, err := json.Marshal(user)
	if err != nil {
		return jsonResponse(500, `{"message":"failed to encode user"}`), nil
	}

	// ユーザーを返す
	return jsonResponse(200, string(body)), nil
}
