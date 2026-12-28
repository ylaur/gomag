package middleware

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ylaur/goMAG/backend/internal/apperr"
	"github.com/ylaur/goMAG/backend/internal/models"
	"github.com/ylaur/goMAG/backend/internal/repositories"
)

const userKey = "user"

// IdentifyTemporary afla cine face cererea din antetul X-User-ID pentru testing deoc pana bag jwt
func IdentifyTemporary(users *repositories.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("X-User-ID")
		if header == "" {
			c.Next() //merge mai departe si fara user la guest
			return
		}
		id, err := strconv.ParseInt(header, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "autentificare invalida"})
			return
		}
		user, err := users.FindByID(id)
		if errors.Is(err, apperr.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "autentificare invalida"})
			return
		}
		if err != nil {
			log.Println("eroare la identificare:", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "eroare interna"})
			return
		}
		if user.Status != models.StatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "contul nu este activ"})
			return
		}
		c.Set(userKey, user)
		c.Next()
	}
}

// userul logat sau nil daca este guest
func CurrentUser(c *gin.Context) *models.User {
	value, ok := c.Get(userKey)
	if !ok {
		return nil
	}
	return value.(*models.User)
}

// opreste guest-ul
func RequireLogin(c *gin.Context) {
	if CurrentUser(c) == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "trebuie sa fii autentificat"})
		return
	}
	c.Next()
}

// opreste userii cu alt rol cu 403
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "trebuie sa fii autentificat"})
			return
		}
		if !slices.Contains(roles, user.Role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "nu ai voie sa faci asta"})
			return
		}
		c.Next()
	}
}
