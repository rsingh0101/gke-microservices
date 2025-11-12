package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/Brief.io/backend/internal/sqlc/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func (m *MockQueries) UpdateNextMonth(ctx context.Context, params db.UpdateNextMonthParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func TestNextMonthService_UpdateNextMonth(t *testing.T) {
	mockQueries := new(MockQueries)
	service := NewNextMonthService(mockQueries)

	params := db.UpdateNextMonthParams{
		CurrentBalance: sql.NullFloat64{
			Float64: 100.0,
			Valid:   true,
		},
		CurrentIncome: sql.NullFloat64{
			Float64: 50.0,
			Valid:   true,
		},
		AgeMonths:      0,
		AgeYears:       0,
		PhysicalHealth: 80,
		ID:             1,
	}

	mockQueries.On(
		"UpdateNextMonth",
		mock.Anything,
		mock.MatchedBy(func(p db.UpdateNextMonthParams) bool {
			return p.CurrentBalance.Float64 == 150.0 &&
				p.CurrentIncome.Float64 == 50.0
		}),
	).Return(nil)

	err := service.UpdateNextMonth(context.Background(), params.ID)
	assert.NoError(t, err)
	mockQueries.AssertExpectations(t)

}
