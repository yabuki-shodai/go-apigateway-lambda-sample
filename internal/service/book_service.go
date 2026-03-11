package service

import (
	"context"

	"go-terraform-api/internal/repository"
)

type BookService struct {
	repo repository.CatalogRepository
}

func NewBookService(repo repository.CatalogRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) ListBooks(ctx context.Context) ([]repository.Book, error) {
	return s.repo.ListBooks(ctx)
}

func (s *BookService) GetBookByID(ctx context.Context, id int) (*repository.Book, error) {
	return s.repo.GetBookByID(ctx, id)
}
