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

func TestBookHandlerHandle(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewBookService(repo)
	h := NewBookHandler(svc)
	r := router.NewBookRouter(h)

	resp, err := r.Router(context.Background(), events.APIGatewayV2HTTPRequest{})
	if err != nil {
		t.Fatalf("Router returned error: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	if got := resp.Headers["Content-Type"]; got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var books []repository.Book
	if err := json.Unmarshal([]byte(resp.Body), &books); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if len(books) != 2 {
		t.Fatalf("expected 2 books, got %d", len(books))
	}

	if books[0].Title != "Clean Architecture" {
		t.Fatalf("expected first book title Clean Architecture, got %q", books[0].Title)
	}
}

func TestBookHandlerHandlePost(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewBookService(repo)
	h := NewBookHandler(svc)
	r := router.NewBookRouter(h)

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

func TestBookHandlerHandleGetByID(t *testing.T) {
	repo := repository.NewInMemoryCatalogRepository()
	svc := service.NewBookService(repo)
	h := NewBookHandler(svc)
	r := router.NewBookRouter(h)

	resp, err := r.Router(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{
			"bookId": "1",
		},
	})
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var book repository.Book
	if err := json.Unmarshal([]byte(resp.Body), &book); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if book.Title != "Clean Architecture" {
		t.Fatalf("expected book title Clean Architecture, got %q", book.Title)
	}
}
