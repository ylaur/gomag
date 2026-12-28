package repositories

import (
	"gorm.io/gorm"

	"github.com/ylaur/goMAG/backend/internal/models"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Latest intoarce cele mai noi produse din magazin.
func (r *ProductRepository) Latest(limit int) ([]models.CatalogProduct, error) {
	products := []models.CatalogProduct{}
	err := r.db.Order("created_at DESC, id DESC").Limit(limit).Find(&products).Error
	return products, err
}

// Exists spune daca produsul este vizibil in magazin.
func (r *ProductRepository) Exists(id int64) (bool, error) {
	var n int64
	err := r.db.Model(&models.CatalogProduct{}).Where("id = ?", id).Count(&n).Error
	return n > 0, err
}
