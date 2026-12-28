package repositories

import (
	"errors"

	"gorm.io/gorm"

	"github.com/ylaur/goMAG/backend/internal/apperr"
	"github.com/ylaur/goMAG/backend/internal/models"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) ListByProduct(productID int64, limit, offset int) ([]models.Review, error) {
	reviews := []models.Review{}
	err := r.db.Where("product_id = ? AND is_hidden = ?", productID, false).
		Order("created_at DESC, id DESC").Limit(limit).Offset(offset).
		Find(&reviews).Error
	return reviews, err
}

func (r *ReviewRepository) FindByID(id int64) (*models.Review, error) {
	var review models.Review
	err := r.db.Take(&review, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &review, nil
}

// Create completeaza si review.ID cu id-ul ales de baza de date.
func (r *ReviewRepository) Create(review *models.Review) error {
	err := r.db.Create(review).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) { // UNIQUE (product_id, user_id)
		return apperr.ErrConflict
	}
	return err
}

// Update: cu Select se scriu si valorile goale, de exemplu un titlu sters.
func (r *ReviewRepository) Update(review *models.Review) error {
	return r.db.Model(review).Select("Rating", "Title", "Body").Updates(review).Error
}

func (r *ReviewRepository) Delete(id int64) error {
	res := r.db.Delete(&models.Review{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
