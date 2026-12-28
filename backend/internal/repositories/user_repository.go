package repositories

import (
	"errors"

	"gorm.io/gorm"

	"github.com/ylaur/goMAG/backend/internal/apperr"
	"github.com/ylaur/goMAG/backend/internal/models"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// SELECT * FROM users WHERE id = ? LIMIT 1
func (r *UserRepository) FindByID(id int64) (*models.User, error) {
	var user models.User
	err := r.db.Take(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// List intoarce o pagina de utilizatori si numarul lor total.
func (r *UserRepository) List(limit, offset int) ([]models.User, int64, error) {
	var total int64
	if err := r.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	users := []models.User{}
	err := r.db.Order("id").Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

// UPDATE users SET role = ? WHERE id = ?
func (r *UserRepository) UpdateRole(id int64, role string) error {
	return r.updateColumn(id, "role", role)
}

func (r *UserRepository) UpdateStatus(id int64, status string) error {
	return r.updateColumn(id, "status", status)
}

func (r *UserRepository) updateColumn(id int64, column, value string) error {
	res := r.db.Model(&models.User{}).Where("id = ?", id).Update(column, value)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
