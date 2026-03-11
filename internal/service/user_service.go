package service

import (
	"context"

	"go-terraform-api/internal/repository"
)

type UserService struct {
	repo repository.CatalogRepository
}

func NewUserService(repo repository.CatalogRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) ListUsers(ctx context.Context) ([]repository.User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*repository.User, error) {
	return s.repo.GetUserByID(ctx, id)
}
