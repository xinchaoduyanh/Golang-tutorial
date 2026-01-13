package repository

import (
	"clean_architecture/internal/dto"
	"clean_architecture/internal/models"

	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *models.Product) error
	FindByID(id uint) (*models.Product, error)
	FindAll(query dto.ProductQuery) ([]models.Product, int64, error)
	Update(product *models.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) FindAll(query dto.ProductQuery) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	db := r.db.Model(&models.Product{})

	// Search
	if query.Search != "" {
		db = db.Where("name LIKE ? OR description LIKE ?",
			"%"+query.Search+"%", "%"+query.Search+"%")
	}

	// Price filter
	if query.MinPrice != nil {
		db = db.Where("price >= ?", *query.MinPrice)
	}
	if query.MaxPrice != nil {
		db = db.Where("price <= ?", *query.MaxPrice)
	}

	// Stock filter
	if query.InStock != nil && *query.InStock {
		db = db.Where("stock > 0")
	}

	// Count total
	db.Count(&total)

	// Pagination
	offset := (query.Page - 1) * query.PerPage
	err := db.Order(query.Sort + " " + query.Order).
		Offset(offset).
		Limit(query.PerPage).
		Find(&products).Error

	return products, total, err
}

func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}
