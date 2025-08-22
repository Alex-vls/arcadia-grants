package services

import (
	"context"
	"fmt"
	"time"

	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/database"
)

// GrantsService handles grant-related operations
type GrantsService struct {
	db *database.DB
	bc *blockchain.Client
}

// NewGrantsService creates a new grants service
func NewGrantsService(db *database.DB, bc *blockchain.Client) *GrantsService {
	return &GrantsService{
		db: db,
		bc: bc,
	}
}

// CreateGrant creates a new grant
func (s *GrantsService) CreateGrant(ctx context.Context, grant *database.Grant) error {
	// Validate grant data
	if err := s.validateGrant(grant); err != nil {
		return fmt.Errorf("invalid grant data: %w", err)
	}

	// Create grant in database
	if err := s.db.Create(grant).Error; err != nil {
		return fmt.Errorf("failed to create grant in database: %w", err)
	}

	// TODO: Create grant on blockchain
	// This would involve calling the smart contract

	return nil
}

// GetGrant retrieves a grant by ID
func (s *GrantsService) GetGrant(ctx context.Context, id uint) (*database.Grant, error) {
	var grant database.Grant
	if err := s.db.Preload("Votes").Preload("VotingSession").Preload("Distributions").First(&grant, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get grant: %w", err)
	}
	return &grant, nil
}

// GetGrants retrieves grants with pagination and filters
func (s *GrantsService) GetGrants(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.Grant, int64, error) {
	var grants []database.Grant
	var total int64

	query := s.db.Model(&database.Grant{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count grants: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Preload("Votes").Preload("VotingSession").Preload("Distributions").
		Offset(offset).Limit(limit).Order("created_at DESC").Find(&grants).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get grants: %w", err)
	}

	return grants, total, nil
}

// UpdateGrant updates a grant
func (s *GrantsService) UpdateGrant(ctx context.Context, grant *database.Grant) error {
	if err := s.db.Save(grant).Error; err != nil {
		return fmt.Errorf("failed to update grant: %w", err)
	}
	return nil
}

// UpdateGrantByID updates a grant by ID with updates map
func (s *GrantsService) UpdateGrantByID(ctx context.Context, id uint, updates map[string]interface{}) error {
	if err := s.db.Model(&database.Grant{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update grant: %w", err)
	}
	return nil
}

// GetGrantApplications retrieves applications for a specific grant
func (s *GrantsService) GetGrantApplications(ctx context.Context, grantID uint) ([]database.Grant, error) {
	var applications []database.Grant
	if err := s.db.Where("grant_id = ?", grantID).Find(&applications).Error; err != nil {
		return nil, fmt.Errorf("failed to get grant applications: %w", err)
	}
	return applications, nil
}

// GetGrantStats retrieves grant statistics
func (s *GrantsService) GetGrantStats(ctx context.Context) (map[string]interface{}, error) {
	var totalGrants int64
	if err := s.db.Model(&database.Grant{}).Count(&totalGrants).Error; err != nil {
		return nil, fmt.Errorf("failed to count grants: %w", err)
	}

	var activeGrants int64
	if err := s.db.Model(&database.Grant{}).Where("is_active = ?", true).Count(&activeGrants).Error; err != nil {
		return nil, fmt.Errorf("failed to count active grants: %w", err)
	}

	var approvedGrants int64
	if err := s.db.Model(&database.Grant{}).Where("status = ?", "approved").Count(&approvedGrants).Error; err != nil {
		return nil, fmt.Errorf("failed to count approved grants: %w", err)
	}

	stats := map[string]interface{}{
		"total_grants":    totalGrants,
		"active_grants":   activeGrants,
		"approved_grants": approvedGrants,
		"approval_rate":   float64(approvedGrants) / float64(totalGrants) * 100,
	}

	return stats, nil
}

// DeleteGrant deletes a grant
func (s *GrantsService) DeleteGrant(ctx context.Context, id uint) error {
	if err := s.db.Delete(&database.Grant{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete grant: %w", err)
	}
	return nil
}

// SubmitGrant submits a grant for voting
func (s *GrantsService) SubmitGrant(ctx context.Context, id uint) error {
	grant, err := s.GetGrant(ctx, id)
	if err != nil {
		return err
	}

	if grant.Status != "draft" {
		return fmt.Errorf("grant must be in draft status to submit")
	}

	grant.Status = "submitted"
	return s.UpdateGrant(ctx, grant)
}

// StartVoting starts voting for a grant
func (s *GrantsService) StartVoting(ctx context.Context, id uint, duration time.Duration) error {
	grant, err := s.GetGrant(ctx, id)
	if err != nil {
		return err
	}

	if grant.Status != "submitted" {
		return fmt.Errorf("grant must be submitted to start voting")
	}

	// Create voting session
	votingSession := &database.VotingSession{
		GrantID:           id,
		StartTime:         time.Now(),
		EndTime:           time.Now().Add(duration),
		TotalWeight:       "0",
		ApprovalThreshold: "6000", // 60%
		YesVotes:          "0",
		NoVotes:           "0",
		Active:            true,
		Finalized:         false,
	}

	if err := s.db.Create(votingSession).Error; err != nil {
		return fmt.Errorf("failed to create voting session: %w", err)
	}

	// Update grant status
	grant.Status = "voting"
	grant.VotingEndTime = &votingSession.EndTime
	return s.UpdateGrant(ctx, grant)
}

// Vote casts a vote on a grant
func (s *GrantsService) Vote(ctx context.Context, grantID uint, voter string, weight string, approved bool, reason string) error {
	// Check if voting is active
	var votingSession database.VotingSession
	if err := s.db.Where("grant_id = ? AND active = ?", grantID, true).First(&votingSession).Error; err != nil {
		return fmt.Errorf("no active voting session for this grant")
	}

	if time.Now().After(votingSession.EndTime) {
		return fmt.Errorf("voting has ended")
	}

	// Check if user already voted
	var existingVote database.Vote
	if err := s.db.Where("grant_id = ? AND voter = ?", grantID, voter).First(&existingVote).Error; err == nil {
		return fmt.Errorf("user already voted on this grant")
	}

	// Create vote
	vote := &database.Vote{
		GrantID:   grantID,
		Voter:     voter,
		Weight:    weight,
		Approved:  approved,
		Reason:    reason,
		Timestamp: time.Now(),
	}

	if err := s.db.Create(vote).Error; err != nil {
		return fmt.Errorf("failed to create vote: %w", err)
	}

	// Update voting session
	// TODO: Update total weight and vote counts

	return nil
}

// FinalizeVoting finalizes voting for a grant
func (s *GrantsService) FinalizeVoting(ctx context.Context, id uint) error {
	var votingSession database.VotingSession
	if err := s.db.Where("grant_id = ? AND active = ?", id, true).First(&votingSession).Error; err != nil {
		return fmt.Errorf("no active voting session for this grant")
	}

	if time.Now().Before(votingSession.EndTime) {
		return fmt.Errorf("voting has not ended yet")
	}

	// TODO: Calculate voting results and update grant status
	votingSession.Active = false
	votingSession.Finalized = true

	if err := s.db.Save(&votingSession).Error; err != nil {
		return fmt.Errorf("failed to finalize voting: %w", err)
	}

	return nil
}

// GetUserGrants retrieves grants for a specific user
func (s *GrantsService) GetUserGrants(ctx context.Context, userAddress string) ([]database.Grant, error) {
	var grants []database.Grant
	if err := s.db.Where("applicant = ?", userAddress).Preload("Votes").Preload("VotingSession").Preload("Distributions").Find(&grants).Error; err != nil {
		return nil, fmt.Errorf("failed to get user grants: %w", err)
	}
	return grants, nil
}

// validateGrant validates grant data
func (s *GrantsService) validateGrant(grant *database.Grant) error {
	if grant.Title == "" {
		return fmt.Errorf("title is required")
	}
	if grant.Description == "" {
		return fmt.Errorf("description is required")
	}
	if grant.Applicant == "" {
		return fmt.Errorf("applicant is required")
	}
	if grant.RequestedAmount == "" {
		return fmt.Errorf("requested amount is required")
	}
	if grant.GrantType == "" {
		return fmt.Errorf("grant type is required")
	}

	// Validate grant type
	validTypes := map[string]bool{
		"private":      true,
		"investment":   true,
		"distribution": true,
	}
	if !validTypes[grant.GrantType] {
		return fmt.Errorf("invalid grant type: %s", grant.GrantType)
	}

	return nil
}
