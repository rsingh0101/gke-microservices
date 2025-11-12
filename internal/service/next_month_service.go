package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Brief.io/backend/internal/sqlc/db"
)

type NextMonthService struct {
	queries Queries
}

func NewNextMonthService(q Queries) *NextMonthService {
	return &NextMonthService{queries: q}
}

func (q *NextMonthService) UpdateNextMonth(ctx context.Context, userID int64) error {

	user, err := q.queries.GetUsersByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")

		}

		return err
	}

	newParams := db.UpdateNextMonthParams{
		CurrentBalance: user.CurrentBalance,
		CurrentIncome:  user.CurrentIncome,
		AgeMonths:      user.AgeMonths,
		AgeYears:       user.AgeYears,
		PhysicalHealth: user.PhysicalHealth,
		ID:             user.ID,
	}
	newParams.AgeMonths++
	if newParams.AgeMonths > 11 {
		newParams.AgeMonths = 0
		newParams.AgeYears++
	}
	if newParams.AgeYears >= 40 {
		newParams.PhysicalHealth--
	}
	newParams.CurrentBalance = sql.NullFloat64{
		Float64: user.CurrentIncome.Float64 + user.CurrentBalance.Float64,
		Valid:   true,
	}

	return q.queries.UpdateNextMonth(ctx, newParams)
}
