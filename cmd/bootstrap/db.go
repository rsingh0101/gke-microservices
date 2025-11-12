package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/Brief.io/backend/internal/config"
	"github.com/Brief.io/backend/internal/database"
)

func InitDB(ctx context.Context, cfg *config.Config) *sql.DB {
	var (
		dbConn *sql.DB
		err    error
	)
	switch cfg.Database.Type {
	case "Postgres":

		connString := fmt.Sprintf(
			"host=%s port=%s user=%s dbname=%s sslmode=disable",
			cfg.Database.Postgres.Host,
			cfg.Database.Postgres.Port,
			cfg.Database.Postgres.User,
			cfg.Database.Postgres.DBName,
		)
		dbConn, err = database.ConnectPostgres(ctx, connString)
		if err != nil {
			log.Fatalf("❌ Failed to connect to Postgres: %v", err)
		}
		log.Println("✅ Postgres connected successfully")

	case "Sqlite":
		dbConn, err = database.Connect(ctx, cfg.Database.Sqlite.DBPath, cfg.Database.Schemafile)
		if err != nil {
			log.Fatalf("❌ Failed to connect to SQLite: %v", err)
		}
		log.Println("✅ SQLite connected successfully")

	default:
		log.Fatalf("❌ Unknown database type: %s (expected 'Postgres' or 'Sqlite')", cfg.Database.Type)
	}

	if err := database.BootstrapSchema(dbConn, cfg.Database.Schemafile); err != nil {
		log.Fatalf("❌ Failed to bootstrap schema: %v", err)
	}
	return dbConn
}
