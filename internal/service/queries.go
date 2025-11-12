package service

import (
	"context"

	"github.com/Brief.io/backend/internal/sqlc/db"
)

type Queries interface {
	CreateUsers(ctx context.Context, params db.CreateUsersParams) (*db.CreateUsersRow, error)
	ListUsers(ctx context.Context) ([]db.ListUsersRow, error)
	GetUsersByID(ctx context.Context, id int64) (db.GetUsersByIDRow, error)
	UpdateUsersName(ctx context.Context, params db.UpdateUsersNameParams) error
	DeleteUsers(ctx context.Context, id int64) error
	UpdateNextMonth(ctx context.Context, params db.UpdateNextMonthParams) error
}
