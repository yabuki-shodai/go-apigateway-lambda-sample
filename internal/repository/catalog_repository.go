package repository

import (
	"context"
	"fmt"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type CatalogRepository interface {
	ListUsers(ctx context.Context) ([]User, error)
	GetUserByID(ctx context.Context, id int) (*User, error)
	ListBooks(ctx context.Context) ([]Book, error)
	GetBookByID(ctx context.Context, id int) (*Book, error)
}

type InMemoryCatalogRepository struct{}

func NewInMemoryCatalogRepository() *InMemoryCatalogRepository {
	return &InMemoryCatalogRepository{}
}

func (r *InMemoryCatalogRepository) ListUsers(ctx context.Context) ([]User, error) {
	return []User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}, nil
}

func (r *InMemoryCatalogRepository) GetUserByID(ctx context.Context, id int) (*User, error) {
	users, err := r.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.ID == id {
			found := user
			return &found, nil
		}
	}

	return nil, fmt.Errorf("user not found: %d", id)
}

func (r *InMemoryCatalogRepository) ListBooks(ctx context.Context) ([]Book, error) {
	return []Book{
		{ID: 1, Title: "Clean Architecture"},
		{ID: 2, Title: "Domain-Driven Design"},
	}, nil
}

func (r *InMemoryCatalogRepository) GetBookByID(ctx context.Context, id int) (*Book, error) {
	books, err := r.ListBooks(ctx)
	if err != nil {
		return nil, err
	}

	for _, book := range books {
		if book.ID == id {
			found := book
			return &found, nil
		}
	}

	return nil, fmt.Errorf("book not found: %d", id)
}
