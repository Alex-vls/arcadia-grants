package services

import (
	"context"
	"fmt"
	"time"

	"arcadia-grants/internal/blockchain"
	"arcadia-grants/internal/database"
)

// CharityService handles charity operations
type CharityService struct {
	db *database.DB
	bc *blockchain.Client
}

// NewCharityService creates a new charity service
func NewCharityService(db *database.DB, bc *blockchain.Client) *CharityService {
	return &CharityService{
		db: db,
		bc: bc,
	}
}

// CreateCharityProject creates a new charity project
func (s *CharityService) CreateCharityProject(ctx context.Context, project *database.CharityProject) error {
	// Validate project data
	if err := s.validateCharityProject(project); err != nil {
		return fmt.Errorf("invalid charity project data: %w", err)
	}

	// Create project in database
	if err := s.db.Create(project).Error; err != nil {
		return fmt.Errorf("failed to create charity project in database: %w", err)
	}

	return nil
}

// GetCharityProject retrieves a charity project by ID
func (s *CharityService) GetCharityProject(ctx context.Context, id uint) (*database.CharityProject, error) {
	var project database.CharityProject
	if err := s.db.Preload("Donations").First(&project, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get charity project: %w", err)
	}
	return &project, nil
}

// GetCharityProjects retrieves charity projects with pagination and filters
func (s *CharityService) GetCharityProjects(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.CharityProject, int64, error) {
	var projects []database.CharityProject
	var total int64

	query := s.db.Model(&database.CharityProject{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count charity projects: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Preload("Donations").Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get charity projects: %w", err)
	}

	return projects, total, nil
}

// UpdateCharityProject updates a charity project
func (s *CharityService) UpdateCharityProject(ctx context.Context, id uint, updates map[string]interface{}) error {
	if err := s.db.Model(&database.CharityProject{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update charity project: %w", err)
	}
	return nil
}

// DeleteCharityProject deletes a charity project
func (s *CharityService) DeleteCharityProject(ctx context.Context, id uint) error {
	if err := s.db.Delete(&database.CharityProject{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete charity project: %w", err)
	}
	return nil
}

// CreateDonation creates a new donation
func (s *CharityService) CreateDonation(ctx context.Context, donation *database.Donation) error {
	// Validate donation data
	if err := s.validateDonation(donation); err != nil {
		return fmt.Errorf("invalid donation data: %w", err)
	}

	// Create donation in database
	if err := s.db.Create(donation).Error; err != nil {
		return fmt.Errorf("failed to create donation in database: %w", err)
	}

	// Update project total raised
	if err := s.updateProjectTotalRaised(donation.ProjectID); err != nil {
		return fmt.Errorf("failed to update project total raised: %w", err)
	}

	return nil
}

// GetDonation retrieves a donation by ID
func (s *CharityService) GetDonation(ctx context.Context, id uint) (*database.Donation, error) {
	var donation database.Donation
	if err := s.db.Preload("Project").First(&donation, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get donation: %w", err)
	}
	return &donation, nil
}

// GetDonations retrieves donations with pagination and filters
func (s *CharityService) GetDonations(ctx context.Context, filters map[string]interface{}, page, limit int) ([]database.Donation, int64, error) {
	var donations []database.Donation
	var total int64

	query := s.db.Model(&database.Donation{})

	// Apply filters
	for key, value := range filters {
		query = query.Where(key, value)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count donations: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := query.Preload("Project").Offset(offset).Limit(limit).Order("created_at DESC").Find(&donations).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get donations: %w", err)
	}

	return donations, total, nil
}

// GetProjectDonations retrieves donations for a specific project
func (s *CharityService) GetProjectDonations(ctx context.Context, projectID uint) ([]database.Donation, error) {
	var donations []database.Donation
	if err := s.db.Where("project_id = ?", projectID).Preload("Project").Find(&donations).Error; err != nil {
		return nil, fmt.Errorf("failed to get project donations: %w", err)
	}
	return donations, nil
}

// GetDonorDonations retrieves donations from a specific donor
func (s *CharityService) GetDonorDonations(ctx context.Context, donor string) ([]database.Donation, error) {
	var donations []database.Donation
	if err := s.db.Where("donor = ?", donor).Preload("Project").Find(&donations).Error; err != nil {
		return nil, fmt.Errorf("failed to get donor donations: %w", err)
	}
	return donations, nil
}

// CompleteProject marks a project as completed
func (s *CharityService) CompleteProject(ctx context.Context, id uint) error {
	project, err := s.GetCharityProject(ctx, id)
	if err != nil {
		return err
	}

	if project.Completed {
		return fmt.Errorf("project already completed")
	}

	// Update project status
	updates := map[string]interface{}{
		"completed":    true,
		"completed_at": time.Now(),
	}

	if err := s.UpdateCharityProject(ctx, id, updates); err != nil {
		return err
	}

	return nil
}

// GetCharityStats retrieves charity statistics
func (s *CharityService) GetCharityStats(ctx context.Context) (map[string]interface{}, error) {
	var totalProjects int64
	if err := s.db.Model(&database.CharityProject{}).Count(&totalProjects).Error; err != nil {
		return nil, fmt.Errorf("failed to count projects: %w", err)
	}

	var completedProjects int64
	if err := s.db.Model(&database.CharityProject{}).Where("completed = ?", true).Count(&completedProjects).Error; err != nil {
		return nil, fmt.Errorf("failed to count completed projects: %w", err)
	}

	var totalDonations int64
	if err := s.db.Model(&database.Donation{}).Count(&totalDonations).Error; err != nil {
		return nil, fmt.Errorf("failed to count donations: %w", err)
	}

	stats := map[string]interface{}{
		"total_projects":     totalProjects,
		"completed_projects": completedProjects,
		"active_projects":    totalProjects - completedProjects,
		"total_donations":    totalDonations,
		"completion_rate":    float64(completedProjects) / float64(totalProjects) * 100,
	}

	return stats, nil
}

// validateCharityProject validates charity project data
func (s *CharityService) validateCharityProject(project *database.CharityProject) error {
	if project.Title == "" {
		return fmt.Errorf("title is required")
	}
	if project.Description == "" {
		return fmt.Errorf("description is required")
	}
	if project.Category == "" {
		return fmt.Errorf("category is required")
	}
	if project.TargetAmount == "" {
		return fmt.Errorf("target amount is required")
	}

	return nil
}

// validateDonation validates donation data
func (s *CharityService) validateDonation(donation *database.Donation) error {
	if donation.ProjectID == 0 {
		return fmt.Errorf("project ID is required")
	}
	if donation.Donor == "" {
		return fmt.Errorf("donor is required")
	}
	if donation.Amount == "" {
		return fmt.Errorf("amount is required")
	}

	return nil
}

// updateProjectTotalRaised updates the total raised amount for a project
func (s *CharityService) updateProjectTotalRaised(projectID uint) error {
	var totalRaised string
	if err := s.db.Model(&database.Donation{}).
		Where("project_id = ?", projectID).
		Select("COALESCE(SUM(CAST(amount AS DECIMAL)), '0')").
		Scan(&totalRaised).Error; err != nil {
		return fmt.Errorf("failed to calculate total raised: %w", err)
	}

	if err := s.db.Model(&database.CharityProject{}).
		Where("id = ?", projectID).
		Update("total_raised", totalRaised).Error; err != nil {
		return fmt.Errorf("failed to update total raised: %w", err)
	}

	return nil
}
