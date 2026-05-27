package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"http_server/internal/auth"
	"http_server/internal/middleware"
	"http_server/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserHandler_GetMe(t *testing.T) {
	mockSvc := new(MockUserService)
	h := NewUserHandler(mockSvc)

	t.Run("success", func(t *testing.T) {
		user := &model.User{
			ID:        1,
			Username:  "testuser",
			Email:     "test@example.com",
			Role:      "user",
			CreatedAt: time.Now(),
		}

		mockSvc.On("GetByID", mock.Anything, 1).Return(user, nil).Once()

		req, _ := http.NewRequest("GET", "/users/me", nil)
		// Simulate AuthMiddleware setting the user claims in context
		claims := &auth.Claims{UserID: 1, Email: "test@example.com", Role: "user"}
		ctx := context.WithValue(req.Context(), middleware.UserKey, claims)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.GetMe(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp map[string]interface{}
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Equal(t, float64(1), resp["id"])
		assert.Equal(t, "testuser", resp["username"])
		mockSvc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockSvc.On("GetByID", mock.Anything, 1).Return(nil, nil).Once()

		req, _ := http.NewRequest("GET", "/users/me", nil)
		claims := &auth.Claims{UserID: 1}
		ctx := context.WithValue(req.Context(), middleware.UserKey, claims)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		h.GetMe(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestAuthHandler_Register(t *testing.T) {
	mockSvc := new(MockUserService)
	h := NewAuthHandler(mockSvc)

	t.Run("success", func(t *testing.T) {
		user := &model.User{
			ID:        1,
			Username:  "newuser",
			Email:     "new@example.com",
			Role:      "user",
			CreatedAt: time.Now(),
		}

		mockSvc.On("Register", mock.Anything, "newuser", "new@example.com", "password").Return(user, nil).Once()

		body := map[string]string{
			"username": "newuser",
			"email":    "new@example.com",
			"password": "password",
		}
		jsonBody, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))

		rr := httptest.NewRecorder()
		h.Register(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("bad request - invalid json", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBufferString("invalid json"))

		rr := httptest.NewRecorder()
		h.Register(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}
