package services

import (
	"context"

	"medium-service/internal/models"
)

type ProductStore interface {
	GetAll(ctx context.Context) ([]models.Product, error)
}

type ProductService struct {
	repo ProductStore
}

func NewProductService(repo ProductStore) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List(ctx context.Context) ([]models.Product, error) {
	return s.repo.GetAll(ctx)
}
