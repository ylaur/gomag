package services

import (
	"github.com/ylaur/goMAG/backend/internal/apperr"
	"github.com/ylaur/goMAG/backend/internal/models"
	"github.com/ylaur/goMAG/backend/internal/repositories"
)

type ReviewInput struct {
	Rating int
	Title  string
	Body   string
}

type ReviewService struct {
	reviews  *repositories.ReviewRepository
	products *repositories.ProductRepository
}

func NewReviewService(reviews *repositories.ReviewRepository, products *repositories.ProductRepository) *ReviewService {
	return &ReviewService{reviews: reviews, products: products}
}

// canEdit este regula principala autorul sau un admin.
func canEdit(actor *models.User, review *models.Review) bool {
	return review.UserID == actor.ID || actor.IsAdmin()
}

func (s *ReviewService) ListByProduct(productID int64, page, limit int) ([]models.Review, error) {
	if err := s.checkProduct(productID); err != nil {
		return nil, err
	}
	return s.reviews.ListByProduct(productID, limit, (page-1)*limit)
}

func (s *ReviewService) Create(actor *models.User, productID int64, in ReviewInput) (*models.Review, error) {
	if err := s.checkProduct(productID); err != nil {
		return nil, err
	}
	review := &models.Review{
		ProductID: productID,
		UserID:    actor.ID, // din contul logat, niciodata din JSON
		Rating:    in.Rating,
		Title:     in.Title,
		Body:      in.Body,
	}
	if err := s.reviews.Create(review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *ReviewService) Update(actor *models.User, id int64, in ReviewInput) (*models.Review, error) {
	review, err := s.reviews.FindByID(id)
	if err != nil {
		return nil, err
	}
	if !canEdit(actor, review) {
		return nil, apperr.ErrForbidden
	}
	review.Rating, review.Title, review.Body = in.Rating, in.Title, in.Body
	if err := s.reviews.Update(review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *ReviewService) Delete(actor *models.User, id int64) error {
	review, err := s.reviews.FindByID(id)
	if err != nil {
		return err
	}
	if !canEdit(actor, review) {
		return apperr.ErrForbidden
	}
	return s.reviews.Delete(id)
}

func (s *ReviewService) checkProduct(id int64) error {
	ok, err := s.products.Exists(id)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.ErrNotFound
	}
	return nil
}
