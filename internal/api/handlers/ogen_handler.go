package api

import (
	"context"
	"database/sql"

	gen "github.com/Brief.io/backend/internal/api/gen"
	"github.com/Brief.io/backend/internal/service"
)

type OgenHandler struct {
	userService      *service.UserService
	nextMonthService *service.NextMonthService
}

// CreateUser implements api.Handler.
func (h *OgenHandler) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.User, error) {
	user, err := h.userService.CreateUsers(ctx, service.CreateUserRequest{
		FirstName: req.FirstName,
		LastName:  req.LastName,
	})
	if err != nil {
		return nil, err
	}
	return &gen.User{
		ID:             user.ID,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		CurrentBalance: nullFloat64ToFloat64(user.CurrentBalance),
		CurrentIncome:  nullFloat64ToFloat64(user.CurrentIncome),
		AgeYears:       int64(user.AgeYears),
		AgeMonths:      int64(user.AgeMonths),
	}, nil
}

// DeleteUser implements api.Handler.
func (h *OgenHandler) DeleteUser(ctx context.Context, params gen.DeleteUserParams) error {
	return h.userService.DeleteUser(ctx, int64(params.ID))
}

// ListUsers implements api.Handler.
func (h *OgenHandler) ListUsers(ctx context.Context) ([]gen.User, error) {
	users, err := h.userService.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	var resp []gen.User
	for _, u := range users {
		resp = append(resp, gen.User{
			ID:             u.ID,
			FirstName:      u.FirstName,
			LastName:       u.LastName,
			CurrentBalance: u.CurrentBalance,
			CurrentIncome:  u.CurrentIncome,
			AgeYears:       u.AgeYears,
			AgeMonths:      u.AgeMonths,
		})
	}
	return resp, nil
}

// UpdateUserName implements api.Handler.
func (h *OgenHandler) UpdateUserName(ctx context.Context, req *gen.UpdateUserNameRequest) error {
	err := h.userService.UpdateUserName(ctx, service.CreateUserRequest{
		FirstName: req.FirstName,
		LastName:  req.LastName,
	})
	if err != nil {
		return err
	}
	return nil
}

func NewOgenHandler(userSvc *service.UserService, nextSvc *service.NextMonthService) *OgenHandler {
	return &OgenHandler{
		userService:      userSvc,
		nextMonthService: nextSvc,
	}
}

// --- Other ogen handlers (list, create, update, delete) ---

func (h *OgenHandler) NextMonth(ctx context.Context, params gen.NextMonthParams) error {
	return h.nextMonthService.UpdateNextMonth(ctx, int64(params.ID))
}

func nullFloat64ToFloat64(n sql.NullFloat64) float64 {
	if n.Valid {
		return n.Float64
	}
	return 0.0
}
