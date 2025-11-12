package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// RegisterRoutes registers all API routes to a ServeMux
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/ping", pingHandler)
	mux.HandleFunc("/users", usersHandler(db))
}

// Simple ping
func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))
}

// Example handler using DB
func usersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, username, email, created_at FROM users")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		type User struct {
			ID        int    `json:"id"`
			Username  string `json:"username"`
			Email     string `json:"email"`
			CreatedAt string `json:"created_at"`
		}

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			users = append(users, u)
		}

		json.NewEncoder(w).Encode(users)
	}
}
