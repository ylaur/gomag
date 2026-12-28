package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ylaur/goMAG/backend/internal/apperr"
)

// respondError transforma eroarea aplicatiei in cod HTTP.
func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, apperr.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, apperr.ErrConflict):
		status = http.StatusConflict
	}
	if status == http.StatusInternalServerError {
		log.Println("eroare interna:", err) // detaliile raman in log
		c.JSON(status, gin.H{"error": "eroare interna"})
		return
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id invalid"})
		return 0, false
	}
	return id, true
}

// parsePage citeste ?page=1&limit=20.
func parsePage(c *gin.Context) (page, limit int, ok bool) {
	page, errPage := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, errLimit := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if errPage != nil || errLimit != nil || page < 1 || page > 100000 || limit < 1 || limit > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page sau limit invalid"})
		return 0, 0, false
	}
	return page, limit, true
}
