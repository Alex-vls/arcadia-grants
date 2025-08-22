package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/database"
)

// VotingService handles voting-related operations
type VotingService struct {
	db *database.DB
	bc *blockchain.Client
}

// NewVotingService creates a new voting service
func NewVotingService(db *database.DB, bc *blockchain.Client) *VotingService {
	return &VotingService{
		db: db,
		bc: bc,
	}
}

// GetVotingSession retrieves a voting session by grant ID
func (s *VotingService) GetVotingSession(ctx context.Context, grantID uint) (*database.VotingSession, error) {
	var session database.VotingSession
	if err := s.db.Where("grant_id = ?", grantID).First(&session).Error; err != nil {
		return nil, fmt.Errorf("failed to get voting session: %w", err)
	}
	return &session, nil
}

// GetVotes retrieves votes for a grant
func (s *VotingService) GetVotes(ctx context.Context, grantID uint) ([]database.Vote, error) {
	var votes []database.Vote
	if err := s.db.Where("grant_id = ?", grantID).Find(&votes).Error; err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}
	return votes, nil
}

// GetVote retrieves a specific vote
func (s *VotingService) GetVote(ctx context.Context, grantID uint, voter string) (*database.Vote, error) {
	var vote database.Vote
	if err := s.db.Where("grant_id = ? AND voter = ?", grantID, voter).First(&vote).Error; err != nil {
		return nil, fmt.Errorf("failed to get vote: %w", err)
	}
	return &vote, nil
}

// HasVoted checks if a user has voted on a grant
func (s *VotingService) HasVoted(ctx context.Context, grantID uint, voter string) (bool, error) {
	var count int64
	if err := s.db.Model(&database.Vote{}).Where("grant_id = ? AND voter = ?", grantID, voter).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check vote: %w", err)
	}
	return count > 0, nil
}

// GetVotingStats retrieves voting statistics for a grant
func (s *VotingService) GetVotingStats(ctx context.Context, grantID uint) (map[string]interface{}, error) {
	var session database.VotingSession
	if err := s.db.Where("grant_id = ?", grantID).First(&session).Error; err != nil {
		return nil, fmt.Errorf("failed to get voting session: %w", err)
	}

	var totalVotes int64
	if err := s.db.Model(&database.Vote{}).Where("grant_id = ?", grantID).Count(&totalVotes).Error; err != nil {
		return nil, fmt.Errorf("failed to count votes: %w", err)
	}

	var yesVotes int64
	if err := s.db.Model(&database.Vote{}).Where("grant_id = ? AND approved = ?", grantID, true).Count(&yesVotes).Error; err != nil {
		return nil, fmt.Errorf("failed to count yes votes: %w", err)
	}

	var noVotes int64
	if err := s.db.Model(&database.Vote{}).Where("grant_id = ? AND approved = ?", grantID, false).Count(&noVotes).Error; err != nil {
		return nil, fmt.Errorf("failed to count no votes: %w", err)
	}

	stats := map[string]interface{}{
		"total_votes":        totalVotes,
		"yes_votes":          yesVotes,
		"no_votes":           noVotes,
		"approval_rate":      float64(yesVotes) / float64(totalVotes) * 100,
		"is_active":          session.Active,
		"is_finalized":       session.Finalized,
		"start_time":         session.StartTime,
		"end_time":           session.EndTime,
		"time_remaining":     time.Until(session.EndTime).String(),
		"total_weight":       session.TotalWeight,
		"approval_threshold": session.ApprovalThreshold,
	}

	return stats, nil
}

// IsVotingActive checks if voting is active for a grant
func (s *VotingService) IsVotingActive(ctx context.Context, grantID uint) (bool, error) {
	var session database.VotingSession
	if err := s.db.Where("grant_id = ? AND active = ?", grantID, true).First(&session).Error; err != nil {
		return false, nil // No active session
	}

	return time.Now().Before(session.EndTime), nil
}

// GetVotingDeadline gets the voting deadline for a grant
func (s *VotingService) GetVotingDeadline(ctx context.Context, grantID uint) (*time.Time, error) {
	var session database.VotingSession
	if err := s.db.Where("grant_id = ?", grantID).First(&session).Error; err != nil {
		return nil, fmt.Errorf("failed to get voting session: %w", err)
	}

	return &session.EndTime, nil
}

// Vote submits a vote for a grant
func (s *VotingService) Vote(ctx context.Context, vote *database.Vote) error {
	// Validate vote data
	if err := s.validateVote(vote); err != nil {
		return fmt.Errorf("invalid vote data: %w", err)
	}

	// Check if user has already voted
	hasVoted, err := s.HasVoted(ctx, vote.GrantID, vote.Voter)
	if err != nil {
		return fmt.Errorf("failed to check existing vote: %w", err)
	}
	if hasVoted {
		return fmt.Errorf("user has already voted on this grant")
	}

	// Check if voting is active
	isActive, err := s.IsVotingActive(ctx, vote.GrantID)
	if err != nil {
		return fmt.Errorf("failed to check voting status: %w", err)
	}
	if !isActive {
		return fmt.Errorf("voting is not active for this grant")
	}

	// Create vote in database
	if err := s.db.Create(vote).Error; err != nil {
		return fmt.Errorf("failed to create vote in database: %w", err)
	}

	return nil
}

// GetVotingResults retrieves voting results for a session
func (s *VotingService) GetVotingResults(ctx context.Context, sessionID uint) (map[string]interface{}, error) {
	var session database.VotingSession
	if err := s.db.Preload("Grant").First(&session, sessionID).Error; err != nil {
		return nil, fmt.Errorf("failed to get voting session: %w", err)
	}

	var votes []database.Vote
	if err := s.db.Where("grant_id = ?", session.GrantID).Find(&votes).Error; err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}

	yesVotes := 0
	noVotes := 0
	totalWeight := 0.0

	for _, vote := range votes {
		weight, _ := strconv.ParseFloat(vote.Weight, 64)
		totalWeight += weight
		if vote.Approved {
			yesVotes++
		} else {
			noVotes++
		}
	}

	results := map[string]interface{}{
		"session_id":   sessionID,
		"total_votes":  len(votes),
		"yes_votes":    yesVotes,
		"no_votes":     noVotes,
		"total_weight": totalWeight,
		"finalized":    session.Finalized,
		"grant":        session.Grant,
	}

	return results, nil
}

// GetVotingSessions retrieves voting sessions with pagination and filters
func (s *VotingService) GetVotingSessions(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.VotingSession, int64, error) {
	var sessions []database.VotingSession
	var total int64

	query := s.db.Model(&database.VotingSession{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count voting sessions: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Preload("Grant").Offset(offset).Limit(limit).Order("created_at DESC").Find(&sessions).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get voting sessions: %w", err)
	}

	return sessions, total, nil
}

// CreateVotingSession creates a new voting session
func (s *VotingService) CreateVotingSession(ctx context.Context, session *database.VotingSession) error {
	// Validate session data
	if err := s.validateVotingSession(session); err != nil {
		return fmt.Errorf("invalid voting session data: %w", err)
	}

	// Create session in database
	if err := s.db.Create(session).Error; err != nil {
		return fmt.Errorf("failed to create voting session in database: %w", err)
	}

	return nil
}

// UpdateVotingSession updates a voting session
func (s *VotingService) UpdateVotingSession(ctx context.Context, id uint, updates map[string]interface{}) error {
	if err := s.db.Model(&database.VotingSession{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update voting session: %w", err)
	}
	return nil
}

// DeleteVotingSession deletes a voting session
func (s *VotingService) DeleteVotingSession(ctx context.Context, id uint) error {
	if err := s.db.Delete(&database.VotingSession{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete voting session: %w", err)
	}
	return nil
}

// StartVotingSession starts a voting session
func (s *VotingService) StartVotingSession(ctx context.Context, id uint) error {
	session, err := s.GetVotingSession(ctx, id)
	if err != nil {
		return err
	}

	if session.Active {
		return fmt.Errorf("voting session already active")
	}

	// Update session status
	updates := map[string]interface{}{
		"active":     true,
		"start_time": time.Now(),
	}

	if err := s.UpdateVotingSession(ctx, id, updates); err != nil {
		return err
	}

	return nil
}

// EndVotingSession ends a voting session
func (s *VotingService) EndVotingSession(ctx context.Context, id uint) error {
	session, err := s.GetVotingSession(ctx, id)
	if err != nil {
		return err
	}

	if !session.Active {
		return fmt.Errorf("voting session not active")
	}

	// Update session status
	updates := map[string]interface{}{
		"active":    false,
		"finalized": true,
		"end_time":  time.Now(),
	}

	if err := s.UpdateVotingSession(ctx, id, updates); err != nil {
		return err
	}

	return nil
}

// validateVote validates vote data
func (s *VotingService) validateVote(vote *database.Vote) error {
	if vote.GrantID == 0 {
		return fmt.Errorf("grant ID is required")
	}
	if vote.Voter == "" {
		return fmt.Errorf("voter is required")
	}
	if vote.Weight == "" {
		return fmt.Errorf("weight is required")
	}

	return nil
}

// validateVotingSession validates voting session data
func (s *VotingService) validateVotingSession(session *database.VotingSession) error {
	if session.GrantID == 0 {
		return fmt.Errorf("grant ID is required")
	}
	if session.ApprovalThreshold == "" {
		return fmt.Errorf("approval threshold is required")
	}

	return nil
}
