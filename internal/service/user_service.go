package service

import (
	"context"
	"database/sql"

	"github.com/Brief.io/backend/internal/sqlc/db"
)

// UserService wraps SQLC queries
type UserService struct {
	queries Queries
}

func NewUserService(q Queries) *UserService {
	return &UserService{queries: q}
}

type CreateUserRequest struct {
	ID             int64   `json:"id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	CurrentBalance float64 `json:"current_balance"`
	CurrentIncome  float64 `json:"current_income"`
	AgeYears       int64   `json:"age_years"`
	AgeMonths      int64   `json:"age_months"`
	PhysicalHealth *int64  `json:"physical_health"` // pointer allows detecting absence
}

type UserResponse struct {
	ID             int64   `json:"id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	CurrentBalance float64 `json:"current_balance"`
	CurrentIncome  float64 `json:"current_income"`
	AgeYears       int64   `json:"age_years"`
	AgeMonths      int64   `json:"age_months"`
	PhysicalHealth int64   `json:"physical_health"`
}

// CreateUser wraps SQLC CreateUser
func (s *UserService) CreateUsers(ctx context.Context, req CreateUserRequest) (*db.CreateUsersRow, error) {
	params := db.CreateUsersParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		// CurrentBalance: sql.NullFloat64{Float64: req.CurrentBalance, Valid: true},
		// CurrentIncome:  sql.NullFloat64{Float64: req.CurrentIncome, Valid: true},
		// AgeYears:       int32(req.AgeYears),
		// AgeMonths:      int32(req.AgeMonths),
		CurrentBalance: sql.NullFloat64{Float64: 0, Valid: true},
		CurrentIncome:  sql.NullFloat64{Float64: 0, Valid: true},
		AgeYears:       18,
		AgeMonths:      0,
	}

	if req.PhysicalHealth != nil {
		params.PhysicalHealth = int32(*req.PhysicalHealth)
	} else {
		params.PhysicalHealth = 100 // default value
	}

	return s.queries.CreateUsers(ctx, params)
}

// ListUsers wraps SQLC ListUsers
func (s *UserService) ListUsers(ctx context.Context) ([]UserResponse, error) {
	rows, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]UserResponse, 0, len(rows))
	for _, r := range rows {
		users = append(users, UserResponse{
			ID:             r.ID,
			FirstName:      r.FirstName,
			LastName:       r.LastName,
			CurrentBalance: nullFloatToFloat(r.CurrentBalance),
			CurrentIncome:  nullFloatToFloat(r.CurrentIncome),
			AgeYears:       int64(r.AgeYears),
			AgeMonths:      int64(r.AgeMonths),
			PhysicalHealth: int64(r.PhysicalHealth),
		})
	}
	return users, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (UserResponse, error) {
	row, err := s.queries.GetUsersByID(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	return UserResponse{
		ID:             row.ID,
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		CurrentBalance: nullFloatToFloat(row.CurrentBalance),
		CurrentIncome:  nullFloatToFloat(row.CurrentIncome),
		AgeYears:       int64(row.AgeYears),
		AgeMonths:      int64(row.AgeMonths),
		PhysicalHealth: int64(row.PhysicalHealth),
	}, nil

}

// UpdateUserName wraps SQLC UpdateUserName
func (s *UserService) UpdateUserName(ctx context.Context, req CreateUserRequest) error {
	params := db.UpdateUsersNameParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		ID:        req.ID,
	}
	return s.queries.UpdateUsersName(ctx, params)
}

// DeleteUser wraps SQLC DeleteUser
func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	return s.queries.DeleteUsers(ctx, id)
}

func nullFloatToFloat(n sql.NullFloat64) float64 {
	if n.Valid {
		return n.Float64
	}
	return 0
}
