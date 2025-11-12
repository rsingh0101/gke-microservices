package bootstrap

import (
	"database/sql"
	"log"
	"net/http"

	gen "github.com/Brief.io/backend/internal/api/gen"
	handlers "github.com/Brief.io/backend/internal/api/handlers"
	"github.com/Brief.io/backend/internal/service"
	"github.com/Brief.io/backend/internal/sqlc/db"
)

func InitOgenServer(dbConn *sql.DB) http.Handler {
	// Initialize SQLC queries
	queries := db.New(dbConn)

	// Initialize services
	userService := service.NewUserService(queries)
	nextMonthService := service.NewNextMonthService(queries)

	// Initialize ogen handler
	h := handlers.NewOgenHandler(userService, nextMonthService)

	// Create ogen server
	server, err := gen.NewServer(h)
	if err != nil {
		log.Fatalf("failed to initialize ogen server: %v", err)
	}

	// Wrap with middleware (logging, CORS, etc.)
	// handler := middleware.WrapStandard(server)

	return server
}
