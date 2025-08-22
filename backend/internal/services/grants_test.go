package services

import (
	"context"
	"testing"

	"arcadia-grants/internal/database"
	"arcadia-grants/internal/blockchain"
)

func TestGrantsService_CreateGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grant := &database.Grant{
		Title:           "Test Grant",
		Description:     "Test Description",
		Applicant:       "0x1234567890abcdef",
		RequestedAmount: "10000",
		GrantType:       "development",
		Status:          "pending",
	}

	// Test
	result, err := grantsService.CreateGrant(ctx, grant)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grant to be created")
	}
	if result.Title != grant.Title {
		t.Errorf("Expected title %s, got %s", grant.Title, result.Title)
	}
}

func TestGrantsService_GetGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grantID := uint(1)

	// Test
	result, err := grantsService.GetGrant(ctx, grantID)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grant to be returned")
	}
}

func TestGrantsService_GetGrants(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	filters := map[string]interface{}{
		"status": "pending",
		"type":   "development",
	}
	page := 1
	limit := 10

	// Test
	result, err := grantsService.GetGrants(ctx, filters, page, limit)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grants to be returned")
	}
}

func TestGrantsService_UpdateGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grantID := uint(1)
	updates := map[string]interface{}{
		"title":   "Updated Grant",
		"status":  "approved",
	}

	// Test
	result, err := grantsService.UpdateGrant(ctx, grantID, updates)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grant to be returned")
	}
}

func TestGrantsService_DeleteGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grantID := uint(1)

	// Test
	err := grantsService.DeleteGrant(ctx, grantID)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestGrantsService_ApproveGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grantID := uint(1)
	approvedAmount := "8000"

	// Test
	result, err := grantsService.ApproveGrant(ctx, grantID, approvedAmount)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grant to be returned")
	}
}

func TestGrantsService_RejectGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	grantID := uint(1)
	reason := "Insufficient details"

	// Test
	result, err := grantsService.RejectGrant(ctx, grantID, reason)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grant to be returned")
	}
}

func TestGrantsService_GetGrantApplications(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()
	applicant := "0x1234567890abcdef"
	page := 1
	limit := 10

	// Test
	result, err := grantsService.GetGrantApplications(ctx, applicant, page, limit)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected grants to be returned")
	}
}

func TestGrantsService_GetGrantStats(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	ctx := context.Background()

	// Test
	result, err := grantsService.GetGrantStats(ctx)

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected stats to be returned")
	}
}

func TestGrantsService_validateGrant(t *testing.T) {
	// Setup
	db := &database.DB{}
	bc := &blockchain.Client{}
	grantsService := NewGrantsService(db, bc)

	// Test cases
	testCases := []struct {
		name    string
		grant   *database.Grant
		wantErr bool
	}{
		{
			name: "valid grant",
			grant: &database.Grant{
				Title:           "Test Grant",
				Description:     "Test Description",
				Applicant:       "0x1234567890abcdef",
				RequestedAmount: "10000",
				GrantType:       "development",
			},
			wantErr: false,
		},
		{
			name: "missing title",
			grant: &database.Grant{
				Description:     "Test Description",
				Applicant:       "0x1234567890abcdef",
				RequestedAmount: "10000",
				GrantType:       "development",
			},
			wantErr: true,
		},
		{
			name: "missing description",
			grant: &database.Grant{
				Title:           "Test Grant",
				Applicant:       "0x1234567890abcdef",
				RequestedAmount: "10000",
				GrantType:       "development",
			},
			wantErr: true,
		},
		{
			name: "missing applicant",
			grant: &database.Grant{
				Title:           "Test Grant",
				Description:     "Test Description",
				RequestedAmount: "10000",
				GrantType:       "development",
			},
			wantErr: true,
		},
		{
			name: "invalid amount",
			grant: &database.Grant{
				Title:           "Test Grant",
				Description:     "Test Description",
				Applicant:       "0x1234567890abcdef",
				RequestedAmount: "invalid",
				GrantType:       "development",
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := grantsService.validateGrant(tc.grant)
			if (err != nil) != tc.wantErr {
				t.Errorf("validateGrant() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
