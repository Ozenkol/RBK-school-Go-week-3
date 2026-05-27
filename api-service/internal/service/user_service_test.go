package service

import (
	"context"
	"errors"
	"http_server/internal/auth"
	"http_server/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestUserService_Register(t *testing.T) {
	mockRepo := new(MockUserRepository)
	logger := zap.NewNop()
	svc := NewUserService(mockRepo, logger)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		username := "testuser"
		email := "test@example.com"
		password := "password123"

		mockRepo.On("Create", ctx, mock.AnythingOfType("*model.User")).Return(nil).Once()

		user, err := svc.Register(ctx, username, email, password)

		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, username, user.Username)
		assert.Equal(t, email, user.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		mockRepo.On("Create", ctx, mock.AnythingOfType("*model.User")).Return(errors.New("db error")).Once()

		user, err := svc.Register(ctx, "user", "email@test.com", "pass")

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Equal(t, "db error", err.Error())
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetByID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := NewUserService(mockRepo, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockUser := &model.User{ID: 1}
		mockRepo.On("GetByID", ctx, 1).Return(mockUser, nil).Once()
		user, err := svc.GetByID(ctx, 1)
		assert.NoError(t, err)
		assert.Equal(t, mockUser, user)
	})
}

func TestUserService_GetAll(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := NewUserService(mockRepo, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockUsers := []model.User{{ID: 1}, {ID: 2}}
		mockRepo.On("GetAll", ctx).Return(mockUsers, nil).Once()
		users, err := svc.GetAll(ctx)
		assert.NoError(t, err)
		assert.Equal(t, mockUsers, users)
	})
}

func TestUserService_Delete(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := NewUserService(mockRepo, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo.On("Delete", ctx, 1).Return(nil).Once()
		err := svc.Delete(ctx, 1)
		assert.NoError(t, err)
	})
}

func TestUserService_Login(t *testing.T) {
	mockRepo := new(MockUserRepository)
	logger := zap.NewNop()
	svc := NewUserService(mockRepo, logger)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"
		hash, _ := auth.HashPassword(password)

		mockUser := &model.User{
			ID:           1,
			Email:        email,
			PasswordHash: hash,
			Role:         "user",
		}

		mockRepo.On("GetByEmail", ctx, email).Return(mockUser, nil).Once()

		token, err := svc.Login(ctx, email, password)

		assert.NoError(t, err)
		assert.NotEmpty(t, token)
		mockRepo.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		email := "notfound@example.com"
		mockRepo.On("GetByEmail", ctx, email).Return(nil, nil).Once()

		token, err := svc.Login(ctx, email, "any")

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, "invalid credentials", err.Error())
		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid password", func(t *testing.T) {
		email := "test@example.com"
		hash, _ := auth.HashPassword("correct")

		mockUser := &model.User{
			ID:           1,
			Email:        email,
			PasswordHash: hash,
		}

		mockRepo.On("GetByEmail", ctx, email).Return(mockUser, nil).Once()

		token, err := svc.Login(ctx, email, "wrong")

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, "invalid credentials", err.Error())
		mockRepo.AssertExpectations(t)
	})
}
