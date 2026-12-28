package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ylaur/goMAG/backend/internal/middleware"
	"github.com/ylaur/goMAG/backend/internal/services"
)

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// GET /api/me
func (h *UserHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, middleware.CurrentUser(c))
}

// GET /api/admin/users
func (h *UserHandler) List(c *gin.Context) {
	page, limit, ok := parsePage(c)
	if !ok {
		return
	}
	users, total, err := h.users.List(page, limit)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": users, "page": page, "limit": limit, "total": total})
}

// PATCH /api/admin/users/:id/role
func (h *UserHandler) ChangeRole(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req struct {
		Role string `json:"role" binding:"required,oneof=customer admin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role trebuie sa fie customer sau admin"})
		return
	}
	if err := h.users.ChangeRole(middleware.CurrentUser(c), id, req.Role); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// PATCH /api/admin/users/:id/status
func (h *UserHandler) ChangeStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status" binding:"required,oneof=active blocked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status sa fie active sau blocked"})
		return
	}
	if err := h.users.ChangeStatus(middleware.CurrentUser(c), id, req.Status); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
