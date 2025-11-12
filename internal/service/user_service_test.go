package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/Brief.io/backend/internal/sqlc/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockQueries struct {
	mock.Mock
}

func (m *MockQueries) Createusers(ctx context.Context, params db.CreateUsersParams) (db.CreateUsersRow, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(db.CreateUsersRow), args.Error(1)
}

func (m *MockQueries) Listuserss(ctx context.Context) ([]db.ListUsersRow, error) {
	args := m.Called(ctx)
	return args.Get(0).([]db.ListUsersRow), args.Error(1)
}

func (m *MockQueries) UpdateusersName(ctx context.Context, params db.UpdateUsersNameParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockQueries) Deleteusers(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockQueries) GetusersByID(ctx context.Context, id int64) (db.GetUsersByIDRow, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(db.GetUsersByIDRow), args.Error(1)
}

func TestUserService_CreateUsers(t *testing.T) {
	mockQueries := new(MockQueries)
	service := NewUserService(mockQueries)

	req := CreateUserRequest{
		FirstName:      "John",
		LastName:       "Doe",
		CurrentBalance: 100.0,
		CurrentIncome:  50.0,
		AgeYears:       1,
		AgeMonths:      0,
		PhysicalHealth: nil,
	}

	expectedParams := db.CreateUsersParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		CurrentBalance: sql.NullFloat64{
			Float64: req.CurrentBalance,
			Valid:   true,
		},
		CurrentIncome: sql.NullFloat64{
			Float64: req.CurrentIncome,
			Valid:   true,
		},
		AgeYears:  int32(req.AgeYears),
		AgeMonths: int32(req.AgeMonths),
	}

	expectedRow := db.CreateUsersRow{
		ID:             1,
		FirstName:      "John",
		LastName:       "Doe",
		CurrentBalance: sql.NullFloat64{Float64: 100.0, Valid: true},
		CurrentIncome:  sql.NullFloat64{Float64: 50.0, Valid: true},
		AgeYears:       1,
		AgeMonths:      0,
	}

	mockQueries.On("CreateUser", mock.Anything, expectedParams).Return(expectedRow, nil)

	user, err := service.CreateUsers(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, expectedRow, user)
	mockQueries.AssertExpectations(t)
}

func TestUserService_ListUsers(t *testing.T) {
	mockQueries := new(MockQueries)
	service := NewUserService(mockQueries)

	expected := []db.ListUsersRow{
		{ID: 1, FirstName: "John", LastName: "Doe"},
		{ID: 2, FirstName: "Alice", LastName: "Smith"},
	}

	mockQueries.On("ListUsers", mock.Anything).Return(expected, nil)

	users, err := service.ListUsers(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, expected, users)
	mockQueries.AssertExpectations(t)
}

func TestUserService_UpdateUserName(t *testing.T) {
	mockQueries := new(MockQueries)
	service := NewUserService(mockQueries)

	req := CreateUserRequest{
		ID:        1,
		FirstName: "Johnny",
		LastName:  "Doe",
	}

	expectedParams := db.UpdateUsersNameParams{
		ID:        req.ID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	mockQueries.On("UpdateUserName", mock.Anything, expectedParams).Return(nil)

	err := service.UpdateUserName(context.Background(), req)
	assert.NoError(t, err)
	mockQueries.AssertExpectations(t)
}

func TestUserService_DeleteUser(t *testing.T) {
	mockQueries := new(MockQueries)
	service := NewUserService(mockQueries)

	mockQueries.On("DeleteUser", mock.Anything, int64(1)).Return(nil)

	err := service.DeleteUser(context.Background(), 1)
	assert.NoError(t, err)
	mockQueries.AssertExpectations(t)
}
