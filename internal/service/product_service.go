package service

import (
	"errors"

	"example.com/jcdservice/internal/models"
	"example.com/jcdservice/internal/repository"
)

type ProductService struct {
	Repo *repository.Postgres
}

func NewProductService(repo *repository.Postgres) *ProductService {
	return &ProductService{Repo: repo}
}

func (s *ProductService) Create(name, description string, price float64) (*models.Product, error) {
	if name == "" {
		return nil, errors.New("name required")
	}
	pr := &models.Product{
		Name:        name,
		Description: description,
		Price:       price,
	}
	if err := s.Repo.CreateProduct(pr); err != nil {
		return nil, err
	}
	return pr, nil
}

func (s *ProductService) Get(id string) (*models.Product, error) {
	return s.Repo.GetProductByID(id)
}

func (s *ProductService) List() ([]models.Product, error) {
	return s.Repo.ListProducts()
}
