package services

import (
	"context"
	"fmt"
	"time"

	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/database"
)

// DistributionService handles fund distribution operations
type DistributionService struct {
	db *database.DB
	bc *blockchain.Client
}

// NewDistributionService creates a new distribution service
func NewDistributionService(db *database.DB, bc *blockchain.Client) *DistributionService {
	return &DistributionService{
		db: db,
		bc: bc,
	}
}

// CreateDistribution creates a new distribution record
func (s *DistributionService) CreateDistribution(ctx context.Context, distribution *database.Distribution) error {
	// Validate distribution data
	if err := s.validateDistribution(distribution); err != nil {
		return fmt.Errorf("invalid distribution data: %w", err)
	}

	// Create distribution in database
	if err := s.db.Create(distribution).Error; err != nil {
		return fmt.Errorf("failed to create distribution in database: %w", err)
	}

	return nil
}

// GetDistribution retrieves a distribution by ID
func (s *DistributionService) GetDistribution(ctx context.Context, id uint) (*database.Distribution, error) {
	var distribution database.Distribution
	if err := s.db.Preload("Grant").First(&distribution, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get distribution: %w", err)
	}
	return &distribution, nil
}

// GetDistributions retrieves distributions with pagination and filters
func (s *DistributionService) GetDistributions(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.Distribution, int64, error) {
	var distributions []database.Distribution
	var total int64

	query := s.db.Model(&database.Distribution{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count distributions: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Preload("Grant").Offset(offset).Limit(limit).Order("created_at DESC").Find(&distributions).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get distributions: %w", err)
	}

	return distributions, total, nil
}

// ExecuteDistribution executes a distribution
func (s *DistributionService) ExecuteDistribution(ctx context.Context, id uint) error {
	distribution, err := s.GetDistribution(ctx, id)
	if err != nil {
		return err
	}

	if distribution.Executed {
		return fmt.Errorf("distribution already executed")
	}

	// TODO: Execute distribution on blockchain
	// This would involve calling the smart contract

	// Update distribution status
	distribution.Executed = true
	distribution.Timestamp = time.Now()
	distribution.TransactionHash = "0x..." // TODO: Get from blockchain

	if err := s.db.Save(distribution).Error; err != nil {
		return fmt.Errorf("failed to update distribution: %w", err)
	}

	return nil
}

// GetGrantDistributions retrieves distributions for a specific grant
func (s *DistributionService) GetGrantDistributions(ctx context.Context, grantID uint) ([]database.Distribution, error) {
	var distributions []database.Distribution
	if err := s.db.Where("grant_id = ?", grantID).Preload("Grant").Find(&distributions).Error; err != nil {
		return nil, fmt.Errorf("failed to get grant distributions: %w", err)
	}
	return distributions, nil
}

// GetRecipientDistributions retrieves distributions for a specific recipient
func (s *DistributionService) GetRecipientDistributions(ctx context.Context, recipient string) ([]database.Distribution, error) {
	var distributions []database.Distribution
	if err := s.db.Where("recipient = ?", recipient).Preload("Grant").Find(&distributions).Error; err != nil {
		return nil, fmt.Errorf("failed to get recipient distributions: %w", err)
	}
	return distributions, nil
}

// GetDistributionStats retrieves distribution statistics
func (s *DistributionService) GetDistributionStats(ctx context.Context) (map[string]interface{}, error) {
	var totalDistributions int64
	if err := s.db.Model(&database.Distribution{}).Count(&totalDistributions).Error; err != nil {
		return nil, fmt.Errorf("failed to count distributions: %w", err)
	}

	var executedDistributions int64
	if err := s.db.Model(&database.Distribution{}).Where("executed = ?", true).Count(&executedDistributions).Error; err != nil {
		return nil, fmt.Errorf("failed to count executed distributions: %w", err)
	}

	var pendingDistributions int64
	if err := s.db.Model(&database.Distribution{}).Where("executed = ?", false).Count(&pendingDistributions).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending distributions: %w", err)
	}

	stats := map[string]interface{}{
		"total_distributions":    totalDistributions,
		"executed_distributions": executedDistributions,
		"pending_distributions":  pendingDistributions,
		"execution_rate":         float64(executedDistributions) / float64(totalDistributions) * 100,
	}

	return stats, nil
}

// validateDistribution validates distribution data
func (s *DistributionService) validateDistribution(distribution *database.Distribution) error {
	if distribution.GrantID == 0 {
		return fmt.Errorf("grant ID is required")
	}
	if distribution.Recipient == "" {
		return fmt.Errorf("recipient is required")
	}
	if distribution.Amount == "" {
		return fmt.Errorf("amount is required")
	}

	return nil
}
