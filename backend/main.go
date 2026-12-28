package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/ylaur/goMAG/backend/internal/handlers"
	"github.com/ylaur/goMAG/backend/internal/middleware"
	"github.com/ylaur/goMAG/backend/internal/models"
	"github.com/ylaur/goMAG/backend/internal/repositories"
	"github.com/ylaur/goMAG/backend/internal/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("where .env?")
	}
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("lipseste DB_DSN copiaza in .env") 
		//DB_DSN='magazin_user:Parola_123@tcp(127.0.0.1:3306)/magazin?charset=utf8mb4&parseTime=true&clientFoundRows=true&time_zone=%27%2B00%3A00%27' format
	}

	// "Duplicate entry" din mysql
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal(err)
	}

	//service and handlers
	userRepo := repositories.NewUserRepository(db)
	productRepo := repositories.NewProductRepository(db)
	reviewRepo := repositories.NewReviewRepository(db)

	users := handlers.NewUserHandler(services.NewUserService(userRepo))
	products := handlers.NewProductHandler(productRepo)
	reviews := handlers.NewReviewHandler(services.NewReviewService(reviewRepo, productRepo))

	r := gin.Default()
	api := r.Group("/api", middleware.IdentifyTemporary(userRepo)) // jwt dev needed

	// guest doar access citire
	api.GET("/products/latest", products.Latest)
	api.GET("/products/:id/reviews", reviews.List)

	// membru are orice cont activ
	member := api.Group("", middleware.RequireLogin)
	member.GET("/me", users.Me)
	member.POST("/products/:id/reviews", reviews.Create)
	member.PUT("/reviews/:id", reviews.Update)
	member.DELETE("/reviews/:id", reviews.Delete)

	// admin
	admin := api.Group("/admin", middleware.RequireRole(models.RoleAdmin))
	admin.GET("/users", users.List)
	admin.PATCH("/users/:id/role", users.ChangeRole)
	admin.PATCH("/users/:id/status", users.ChangeStatus)

	if err := r.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
