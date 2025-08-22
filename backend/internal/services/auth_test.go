package services

import (
	"context"
	"testing"
	"time"

	"arcadia-grants/internal/database"
	"arcadia-grants/internal/blockchain"
)

func TestAuthService_RegisterUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	user := &database.User{
		Username:     "testuser",
		Email:        "test@example.com",
		Password:     "password123",
		WalletAddress: "0x1234567890abcdef",
	}

	// Test
	result, err := authService.RegisterUser(ctx, user)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be created")
	}
	if result.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, result.Username)
	}
}

func TestAuthService_LoginUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	email := "test@example.com"
	password := "password123"

	// Test
	result, err := authService.LoginUser(ctx, email, password)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
}

func TestAuthService_AuthenticateByAPIKey(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	apiKey := "test-api-key"

	// Test
	result, err := authService.AuthenticateByAPIKey(ctx, apiKey)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
}

func TestAuthService_AuthenticateByWallet(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	walletAddress := "0x1234567890abcdef"
	signature := "test-signature"
	message := "test-message"

	// Test
	result, err := authService.AuthenticateByWallet(ctx, walletAddress, signature, message)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
}

func TestAuthService_GetUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	userID := uint(1)

	// Test
	result, err := authService.GetUser(ctx, userID)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
}

func TestAuthService_UpdateUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	userID := uint(1)
	updates := map[string]interface{}{
		"username": "updateduser",
		"email":    "updated@example.com",
	}

	// Test
	result, err := authService.UpdateUser(ctx, userID, updates)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
}

func TestAuthService_DeleteUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	userID := uint(1)

	// Test
	err := authService.DeleteUser(ctx, userID)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestAuthService_RegenerateAPIKey(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	userID := uint(1)

	// Test
	result, err := authService.RegenerateAPIKey(ctx, userID)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected user to be returned")
	}
	if result.APIKey == "" {
		t.Error("Expected API key to be generated")
	}
}

func TestAuthService_ChangePassword(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	userID := uint(1)
	oldPassword := "oldpassword"
	newPassword := "newpassword"

	// Test
	err := authService.ChangePassword(ctx, userID, oldPassword, newPassword)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestAuthService_GetUsers(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()
	page := 1
	limit := 10

	// Test
	result, err := authService.GetUsers(ctx, page, limit)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected users to be returned")
	}
}

func TestAuthService_GetUserStats(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	ctx := context.Background()

	// Test
	result, err := authService.GetUserStats(ctx)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected stats to be returned")
	}
}

func TestAuthService_validateUser(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	// Test cases
	testCases := []struct {
		name    string
		user    *database.User
		wantErr bool
	}{
		{
			name: "valid user",
			user: &database.User{
				Username:     "testuser",
				Email:        "test@example.com",
				Password:     "password123",
				WalletAddress: "0x1234567890abcdef",
			},
			wantErr: false,
		},
		{
			name: "missing username",
			user: &database.User{
				Email:        "test@example.com",
				Password:     "password123",
				WalletAddress: "0x1234567890abcdef",
			},
			wantErr: true,
		},
		{
			name: "missing email",
			user: &database.User{
				Username:     "testuser",
				Password:     "password123",
				WalletAddress: "0x1234567890abcdef",
			},
			wantErr: true,
		},
		{
			name: "invalid email",
			user: &database.User{
				Username:     "testuser",
				Email:        "invalid-email",
				Password:     "password123",
				WalletAddress: "0x1234567890abcdef",
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := authService.validateUser(tc.user)
			if (err != nil) != tc.wantErr {
				t.Errorf("validateUser() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestAuthService_generateAPIKey(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	authService := NewAuthService(db, bc)

	// Test
	apiKey := authService.generateAPIKey()

	// Assert
	if apiKey == "" {
		t.Error("Expected API key to be generated")
	}
	if len(apiKey) < 32 {
		t.Error("Expected API key to be at least 32 characters long")
	}
}
