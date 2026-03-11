package handler

import (
	"context"
	"encoding/json"
	"testing"

	"go-terraform-api/internal/repository"
	"go-terraform-api/internal/router"
	"go-terraform-api/internal/service"

	"github.com/aws/aws-lambda-go/events"
)

func TestUserHandlerHandle(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)
	r := router.NewUserRouter(h)

	resp, err := r.Router(context.Background(), events.APIGatewayV2HTTPRequest{})
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	if got := resp.Headers["Content-Type"]; got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var users []repository.User
	if err := json.Unmarshal([]byte(resp.Body), &users); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if users[0].Name != "Alice" {
		t.Fatalf("expected first user name Alice, got %q", users[0].Name)
	}
}

func TestUserHandlerHandlePost(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)
	r := router.NewUserRouter(h)

	resp, err := r.Router(context.Background(), events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "POST",
			},
		},
	})
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	if got := resp.Headers["Content-Type"]; got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(resp.Body), &result); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if result["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", result["status"])
	}
}

func TestUserHandlerHandleGetByID(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewUserService(repo)
	h := NewUserHandler(svc)
	r := router.NewUserRouter(h)

	resp, err := r.Router(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{
			"userId": "1",
		},
	})
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var user repository.User
	if err := json.Unmarshal([]byte(resp.Body), &user); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if user.Name != "Alice" {
		t.Fatalf("expected user name Alice, got %q", user.Name)
	}
}
