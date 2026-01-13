package service

import (
	"clean_architecture/internal/dto"
	"clean_architecture/internal/models"
	"clean_architecture/internal/repository"
	"clean_architecture/pkg/errors"
)

type ProductService interface {
	Create(req dto.CreateProductRequest) (*dto.ProductResponse, error)
	GetByID(id uint) (*dto.ProductResponse, error)
	GetAll(query dto.ProductQuery) (*dto.PaginatedResponse, error)
	Update(id uint, req dto.UpdateProductRequest) (*dto.ProductResponse, error)
	Delete(id uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) Create(req dto.CreateProductRequest) (*dto.ProductResponse, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		IsActive:    true,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, errors.ErrInternal
	}

	return toProductResponse(product), nil
}

func (s *productService) GetByID(id uint) (*dto.ProductResponse, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return toProductResponse(product), nil
}

func (s *productService) GetAll(query dto.ProductQuery) (*dto.PaginatedResponse, error) {
	products, total, err := s.repo.FindAll(query)
	if err != nil {
		return nil, errors.ErrInternal
	}

	var responses []dto.ProductResponse
	for _, product := range products {
		responses = append(responses, *toProductResponse(&product))
	}

	totalPages := int(total) / query.PerPage
	if int(total)%query.PerPage > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse{
		Data: responses,
		Meta: dto.PaginationMeta{
			Page:       query.Page,
			PerPage:    query.PerPage,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *productService) Update(id uint, req dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.repo.Update(product); err != nil {
		return nil, errors.ErrInternal
	}

	return toProductResponse(product), nil
}

func (s *productService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.ErrNotFound
	}
	return s.repo.Delete(id)
}

func toProductResponse(product *models.Product) *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		IsActive:    product.IsActive,
	}
}
