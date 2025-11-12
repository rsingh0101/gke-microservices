package bootstrap

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	handlers "github.com/Brief.io/backend/internal/api/handlers"
	"github.com/Brief.io/backend/internal/middleware"
	"github.com/Brief.io/backend/internal/service"
	"github.com/Brief.io/backend/internal/sqlc/db"
)

func InitRouter(dbConn *sql.DB) *gin.Engine {
	// Initialize SQLC queries
	queries := db.New(dbConn)

	// Initialize services
	userService := service.NewUserService(queries)
	nextMonthService := service.NewNextMonthService(queries)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	nextMonthHandler := handlers.NewNextMonthHandler(nextMonthService)

	// Setup Gin router
	router := gin.Default()
	router.Use(middleware.GinLoggingMiddleware())
	router.Use(middleware.CORSMiddleware())
	// Register routes
	userHandler.RegisterRoutes(router)
	nextMonthHandler.RegisterRoutes(router)

	return router
}
