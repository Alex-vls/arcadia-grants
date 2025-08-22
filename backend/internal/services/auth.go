package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/database"

	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication and authorization
type AuthService struct {
	db *database.DB
	bc *blockchain.Client
}

// NewAuthService creates a new auth service
func NewAuthService(db *database.DB, bc *blockchain.Client) *AuthService {
	return &AuthService{
		db: db,
		bc: bc,
	}
}

// RegisterUser registers a new user
func (s *AuthService) RegisterUser(ctx context.Context, user *database.User) error {
	// Validate user data
	if err := s.validateUser(user); err != nil {
		return fmt.Errorf("invalid user data: %w", err)
	}

	// Check if user already exists
	var existingUser database.User
	if err := s.db.Where("email = ? OR wallet_address = ?", user.Email, user.WalletAddress).First(&existingUser).Error; err == nil {
		return fmt.Errorf("user already exists")
	}

	// Hash password if provided
	if user.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		user.Password = string(hashedPassword)
	}

	// Generate API key
	apiKey, err := s.generateAPIKey()
	if err != nil {
		return fmt.Errorf("failed to generate API key: %w", err)
	}
	user.APIKey = apiKey

	// Create user in database
	if err := s.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user in database: %w", err)
	}

	return nil
}

// LoginUser authenticates a user
func (s *AuthService) LoginUser(ctx context.Context, email, password string) (*database.User, error) {
	var user database.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid password")
	}

	// Update last login
	if err := s.db.Model(&user).Update("last_login", time.Now()).Error; err != nil {
		return nil, fmt.Errorf("failed to update last login: %w", err)
	}

	return &user, nil
}

// AuthenticateByAPIKey authenticates a user by API key
func (s *AuthService) AuthenticateByAPIKey(ctx context.Context, apiKey string) (*database.User, error) {
	var user database.User
	if err := s.db.Where("api_key = ?", apiKey).First(&user).Error; err != nil {
		return nil, fmt.Errorf("invalid API key")
	}

	return &user, nil
}

// AuthenticateByWallet authenticates a user by wallet signature
func (s *AuthService) AuthenticateByWallet(ctx context.Context, walletAddress, signature, message string) (*database.User, error) {
	// TODO: Verify signature on blockchain
	// This would involve calling the blockchain to verify the signature

	var user database.User
	if err := s.db.Where("wallet_address = ?", walletAddress).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Update last login
	if err := s.db.Model(&user).Update("last_login", time.Now()).Error; err != nil {
		return nil, fmt.Errorf("failed to update last login: %w", err)
	}

	return &user, nil
}

// GetUser retrieves a user by ID
func (s *AuthService) GetUser(ctx context.Context, id uint) (*database.User, error) {
	var user database.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by email
func (s *AuthService) GetUserByEmail(ctx context.Context, email string) (*database.User, error) {
	var user database.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetUserByWallet retrieves a user by wallet address
func (s *AuthService) GetUserByWallet(ctx context.Context, walletAddress string) (*database.User, error) {
	var user database.User
	if err := s.db.Where("wallet_address = ?", walletAddress).First(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// UpdateUser updates a user
func (s *AuthService) UpdateUser(ctx context.Context, id uint, updates map[string]interface{}) error {
	if err := s.db.Model(&database.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// DeleteUser deletes a user
func (s *AuthService) DeleteUser(ctx context.Context, id uint) error {
	if err := s.db.Delete(&database.User{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// RegenerateAPIKey regenerates the API key for a user
func (s *AuthService) RegenerateAPIKey(ctx context.Context, id uint) (string, error) {
	apiKey, err := s.generateAPIKey()
	if err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}

	if err := s.db.Model(&database.User{}).Where("id = ?", id).Update("api_key", apiKey).Error; err != nil {
		return "", fmt.Errorf("failed to update API key: %w", err)
	}

	return apiKey, nil
}

// ChangePassword changes a user's password
func (s *AuthService) ChangePassword(ctx context.Context, id uint, oldPassword, newPassword string) error {
	user, err := s.GetUser(ctx, id)
	if err != nil {
		return err
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return fmt.Errorf("invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	if err := s.db.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// GetUsers retrieves users with pagination and filters
func (s *AuthService) GetUsers(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.User, int64, error) {
	var users []database.User
	var total int64

	query := s.db.Model(&database.User{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}

	return users, total, nil
}

// GetUserStats retrieves user statistics
func (s *AuthService) GetUserStats(ctx context.Context) (map[string]interface{}, error) {
	var totalUsers int64
	if err := s.db.Model(&database.User{}).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	var activeUsers int64
	if err := s.db.Model(&database.User{}).Where("last_login > ?", time.Now().AddDate(0, 0, -30)).Count(&activeUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count active users: %w", err)
	}

	var verifiedUsers int64
	if err := s.db.Model(&database.User{}).Where("verified = ?", true).Count(&verifiedUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count verified users: %w", err)
	}

	stats := map[string]interface{}{
		"total_users":       totalUsers,
		"active_users":      activeUsers,
		"verified_users":    verifiedUsers,
		"activity_rate":     float64(activeUsers) / float64(totalUsers) * 100,
		"verification_rate": float64(verifiedUsers) / float64(totalUsers) * 100,
	}

	return stats, nil
}

// validateUser validates user data
func (s *AuthService) validateUser(user *database.User) error {
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}
	if user.WalletAddress == "" {
		return fmt.Errorf("wallet address is required")
	}
	if user.Password == "" {
		return fmt.Errorf("password is required")
	}

	return nil
}

// generateAPIKey generates a random API key
func (s *AuthService) generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
