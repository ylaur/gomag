package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ylaur/goMAG/backend/internal/middleware"
	"github.com/ylaur/goMAG/backend/internal/services"
)

type ReviewHandler struct {
	reviews *services.ReviewService
}

func NewReviewHandler(reviews *services.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviews: reviews}
}

type reviewRequest struct {
	Rating int    `json:"rating" binding:"required,min=1,max=5"`
	Title  string `json:"title" binding:"max=150"`
	Body   string `json:"body" binding:"max=2000"`
}

func bindReview(c *gin.Context) (services.ReviewInput, bool) {
	var req reviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rating intre 1 si 5, titlu de maximum 150 si text de maximum 2000 chars"})
		return services.ReviewInput{}, false
	}
	return services.ReviewInput{Rating: req.Rating, Title: req.Title, Body: req.Body}, true
}

// GET /api/products/:id/reviews
func (h *ReviewHandler) List(c *gin.Context) {
	productID, ok := parseID(c)
	if !ok {
		return
	}
	page, limit, ok := parsePage(c)
	if !ok {
		return
	}
	reviews, err := h.reviews.ListByProduct(productID, page, limit)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": reviews, "page": page, "limit": limit})
}

// POST /api/products/:id/reviews
func (h *ReviewHandler) Create(c *gin.Context) {
	productID, ok := parseID(c)
	if !ok {
		return
	}
	in, ok := bindReview(c)
	if !ok {
		return
	}
	review, err := h.reviews.Create(middleware.CurrentUser(c), productID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, review)
}

// PUT /api/reviews/:id
func (h *ReviewHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	in, ok := bindReview(c)
	if !ok {
		return
	}
	review, err := h.reviews.Update(middleware.CurrentUser(c), id, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, review)
}

// DELETE /api/reviews/:id
func (h *ReviewHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.reviews.Delete(middleware.CurrentUser(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
