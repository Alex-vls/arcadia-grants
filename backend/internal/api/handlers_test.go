package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"arcadia-grants/internal/database"
	"arcadia-grants/internal/services"
)

// Mock services
type MockGrantsService struct {
	mock.Mock
}

func (m *MockGrantsService) CreateGrant(ctx context.Context, grant *database.Grant) error {
	args := m.Called(ctx, grant)
	return args.Error(0)
}

func (m *MockGrantsService) GetGrant(ctx context.Context, id uint) (*database.Grant, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*database.Grant), args.Error(1)
}

func (m *MockGrantsService) GetGrants(ctx context.Context, filters map[string]interface{}, page, limit int) ([]*database.Grant, int64, error) {
	args := m.Called(ctx, filters, page, limit)
	return args.Get(0).([]*database.Grant), args.Get(1).(int64), args.Error(2)
}

func (m *MockGrantsService) UpdateGrant(ctx context.Context, grant *database.Grant) error {
	args := m.Called(ctx, grant)
	return args.Error(0)
}

func (m *MockGrantsService) DeleteGrant(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) RegisterUser(ctx context.Context, user *database.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockAuthService) LoginUser(ctx context.Context, email, password string) (*database.User, error) {
	args := m.Called(ctx, email, password)
	return args.Get(0).(*database.User), args.Error(1)
}

func (m *MockAuthService) AuthenticateByAPIKey(ctx context.Context, apiKey string) (*database.User, error) {
	args := m.Called(ctx, apiKey)
	return args.Get(0).(*database.User), args.Error(1)
}

func (m *MockAuthService) AuthenticateByWallet(ctx context.Context, walletAddress, signature, message string) (*database.User, error) {
	args := m.Called(ctx, walletAddress, signature, message)
	return args.Get(0).(*database.User), args.Error(1)
}

func (m *MockAuthService) GetUser(ctx context.Context, id uint) (*database.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*database.User), args.Error(1)
}

func (m *MockAuthService) UpdateUser(ctx context.Context, id uint, updates map[string]interface{}) error {
	args := m.Called(ctx, id, updates)
	return args.Error(0)
}

func (m *MockAuthService) DeleteUser(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestGrantsHandler_CreateGrant(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockGrantsService := &MockGrantsService{}
	handler := &GrantsHandler{grantsService: mockGrantsService}
	
	router.POST("/grants", handler.CreateGrant)
	
	// Test data
	grantData := map[string]interface{}{
		"title":            "Test Grant",
		"description":      "Test Description",
		"applicant":        "0x1234567890abcdef",
		"requested_amount": "10000",
		"grant_type":       "development",
	}
	
	jsonData, _ := json.Marshal(grantData)
	
	// Mock expectations
	mockGrantsService.On("CreateGrant", mock.Anything, mock.AnythingOfType("*database.Grant")).Return(nil)
	
	// Create request
	req, _ := http.NewRequest("POST", "/grants", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockGrantsService.AssertExpectations(t)
}

func TestGrantsHandler_GetGrant(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockGrantsService := &MockGrantsService{}
	handler := &GrantsHandler{grantsService: mockGrantsService}
	
	router.GET("/grants/:id", handler.GetGrant)
	
	// Mock grant
	mockGrant := &database.Grant{
		ID:              1,
		Title:           "Test Grant",
		Description:     "Test Description",
		Applicant:       "0x1234567890abcdef",
		RequestedAmount: "10000",
		GrantType:       "development",
		Status:          "pending",
	}
	
	// Mock expectations
	mockGrantsService.On("GetGrant", mock.Anything, uint(1)).Return(mockGrant, nil)
	
	// Create request
	req, _ := http.NewRequest("GET", "/grants/1", nil)
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockGrantsService.AssertExpectations(t)
}

func TestGrantsHandler_GetGrants(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockGrantsService := &MockGrantsService{}
	handler := &GrantsHandler{grantsService: mockGrantsService}
	
	router.GET("/grants", handler.GetGrants)
	
	// Mock grants
	mockGrants := []*database.Grant{
		{
			ID:              1,
			Title:           "Test Grant 1",
			Description:     "Test Description 1",
			Applicant:       "0x1234567890abcdef",
			RequestedAmount: "10000",
			GrantType:       "development",
			Status:          "pending",
		},
		{
			ID:              2,
			Title:           "Test Grant 2",
			Description:     "Test Description 2",
			Applicant:       "0xabcdef1234567890",
			RequestedAmount: "20000",
			GrantType:       "education",
			Status:          "approved",
		},
	}
	
	// Mock expectations
	mockGrantsService.On("GetGrants", mock.Anything, mock.Anything, 1, 10).Return(mockGrants, int64(2), nil)
	
	// Create request
	req, _ := http.NewRequest("GET", "/grants?page=1&limit=10", nil)
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockGrantsService.AssertExpectations(t)
}

func TestGrantsHandler_UpdateGrant(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockGrantsService := &MockGrantsService{}
	handler := &GrantsHandler{grantsService: mockGrantsService}
	
	router.PUT("/grants/:id", handler.UpdateGrant)
	
	// Test data
	updateData := map[string]interface{}{
		"title":  "Updated Grant",
		"status": "approved",
	}
	
	jsonData, _ := json.Marshal(updateData)
	
	// Mock expectations
	mockGrantsService.On("UpdateGrant", mock.Anything, mock.AnythingOfType("*database.Grant")).Return(nil)
	
	// Create request
	req, _ := http.NewRequest("PUT", "/grants/1", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockGrantsService.AssertExpectations(t)
}

func TestGrantsHandler_DeleteGrant(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockGrantsService := &MockGrantsService{}
	handler := &GrantsHandler{grantsService: mockGrantsService}
	
	router.DELETE("/grants/:id", handler.DeleteGrant)
	
	// Mock expectations
	mockGrantsService.On("DeleteGrant", mock.Anything, uint(1)).Return(nil)
	
	// Create request
	req, _ := http.NewRequest("DELETE", "/grants/1", nil)
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockGrantsService.AssertExpectations(t)
}

func TestAuthHandler_Register(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockAuthService := &MockAuthService{}
	handler := &AuthHandler{authService: mockAuthService}
	
	router.POST("/auth/register", handler.Register)
	
	// Test data
	userData := map[string]interface{}{
		"username":      "testuser",
		"email":         "test@example.com",
		"password":      "password123",
		"wallet_address": "0x1234567890abcdef",
	}
	
	jsonData, _ := json.Marshal(userData)
	
	// Mock expectations
	mockAuthService.On("RegisterUser", mock.Anything, mock.AnythingOfType("*database.User")).Return(nil)
	
	// Create request
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_Login(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockAuthService := &MockAuthService{}
	handler := &AuthHandler{authService: mockAuthService}
	
	router.POST("/auth/login", handler.Login)
	
	// Test data
	loginData := map[string]interface{}{
		"email":    "test@example.com",
		"password": "password123",
	}
	
	jsonData, _ := json.Marshal(loginData)
	
	// Mock user
	mockUser := &database.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}
	
	// Mock expectations
	mockAuthService.On("LoginUser", mock.Anything, "test@example.com", "password123").Return(mockUser, nil)
	
	// Create request
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandler_GetProfile(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	mockAuthService := &MockAuthService{}
	handler := &AuthHandler{authService: mockAuthService}
	
	router.GET("/auth/profile", handler.GetProfile)
	
	// Mock user
	mockUser := &database.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}
	
	// Mock expectations
	mockAuthService.On("GetUser", mock.Anything, uint(1)).Return(mockUser, nil)
	
	// Create request
	req, _ := http.NewRequest("GET", "/auth/profile", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Perform request
	router.ServeHTTP(w, req)
	
	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	mockAuthService.AssertExpectations(t)
}
