package services

import (
	"github.com/ylaur/goMAG/backend/internal/apperr"
	"github.com/ylaur/goMAG/backend/internal/models"
	"github.com/ylaur/goMAG/backend/internal/repositories"
)

type UserService struct {
	users *repositories.UserRepository
}

func NewUserService(users *repositories.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) List(page, limit int) ([]models.User, int64, error) {
	return s.users.List(limit, (page-1)*limit)
}

// un admin nu isi poate schimba propriul rol nu prea are sens sa ramana magazinu fara admini
func (s *UserService) ChangeRole(actor *models.User, id int64, role string) error {
	if actor.ID == id {
		return apperr.ErrForbidden
	}
	return s.users.UpdateRole(id, role)
}

// un admin nu se poate bloca singur
func (s *UserService) ChangeStatus(actor *models.User, id int64, status string) error {
	if actor.ID == id {
		return apperr.ErrForbidden
	}
	return s.users.UpdateStatus(id, status)
}
