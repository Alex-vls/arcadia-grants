package database

import (
	"time"

	"gorm.io/gorm"
)

// Grant represents a grant application
type Grant struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	Title            string         `json:"title" gorm:"not null"`
	Description      string         `json:"description" gorm:"type:text"`
	Applicant        string         `json:"applicant" gorm:"not null"`
	RequestedAmount  string         `json:"requested_amount" gorm:"not null"`
	ApprovedAmount   string         `json:"approved_amount"`
	GrantType        string         `json:"grant_type" gorm:"not null"`
	Status           string         `json:"status" gorm:"not null"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	VotingEndTime    *time.Time     `json:"voting_end_time"`
	DistributionTime *time.Time     `json:"distribution_time"`
	Metadata         string         `json:"metadata" gorm:"type:jsonb"`
	ContractAddress  string         `json:"contract_address"`
	TransactionHash  string         `json:"transaction_hash"`
	IsActive         bool           `json:"is_active" gorm:"default:true"`

	// Relations
	Votes         []Vote         `json:"votes" gorm:"foreignKey:GrantID"`
	VotingSession *VotingSession `json:"voting_session" gorm:"foreignKey:GrantID"`
	Distributions []Distribution `json:"distributions" gorm:"foreignKey:GrantID"`
}

// Vote represents a vote on a grant
type Vote struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	GrantID   uint           `json:"grant_id" gorm:"not null"`
	SessionID uint           `json:"session_id" gorm:"not null"`
	Voter     string         `json:"voter" gorm:"not null"`
	Weight    string         `json:"weight" gorm:"not null"`
	Approved  bool           `json:"approved" gorm:"not null"`
	Reason    string         `json:"reason" gorm:"type:text"`
	Timestamp time.Time      `json:"timestamp"`
	TxHash    string         `json:"tx_hash"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Grant Grant `json:"grant" gorm:"foreignKey:GrantID"`
}

// VotingSession represents a voting session for a grant
type VotingSession struct {
	ID                uint           `json:"id" gorm:"primaryKey"`
	GrantID           uint           `json:"grant_id" gorm:"not null;uniqueIndex"`
	StartTime         time.Time      `json:"start_time"`
	EndTime           time.Time      `json:"end_time"`
	TotalWeight       string         `json:"total_weight"`
	ApprovalThreshold string         `json:"approval_threshold"`
	YesVotes          string         `json:"yes_votes"`
	NoVotes           string         `json:"no_votes"`
	Active            bool           `json:"active" gorm:"default:true"`
	Finalized         bool           `json:"finalized" gorm:"default:false"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Grant Grant `json:"grant" gorm:"foreignKey:GrantID"`
}

// Distribution represents a fund distribution
type Distribution struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	GrantID         uint           `json:"grant_id" gorm:"not null"`
	Recipient       string         `json:"recipient" gorm:"not null"`
	Amount          string         `json:"amount" gorm:"not null"`
	CharityAmount   string         `json:"charity_amount"`
	Timestamp       time.Time      `json:"timestamp"`
	Executed        bool           `json:"executed" gorm:"default:false"`
	TransactionHash string         `json:"transaction_hash"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Grant Grant `json:"grant" gorm:"foreignKey:GrantID"`
}

// CharityProject represents a charity project
type CharityProject struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	Title           string         `json:"title" gorm:"not null"`
	Name            string         `json:"name" gorm:"not null"`
	Description     string         `json:"description" gorm:"type:text"`
	Category        string         `json:"category" gorm:"not null"`
	Beneficiary     string         `json:"beneficiary" gorm:"not null"`
	TargetAmount    string         `json:"target_amount" gorm:"not null"`
	TotalRaised     string         `json:"total_raised"`
	CollectedAmount string         `json:"collected_amount"`
	StartDate       time.Time      `json:"start_date"`
	EndDate         time.Time      `json:"end_date"`
	Status          string         `json:"status" gorm:"not null"`
	Active          bool           `json:"active" gorm:"default:true"`
	Completed       bool           `json:"completed" gorm:"default:false"`
	CompletedAt     *time.Time     `json:"completed_at"`
	Metadata        string         `json:"metadata" gorm:"type:jsonb"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Donations []Donation `json:"donations" gorm:"foreignKey:ProjectID"`
}

// Donation represents a donation to a charity project
type Donation struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	ProjectID uint           `json:"project_id" gorm:"not null"`
	Donor     string         `json:"donor"`
	Amount    string         `json:"amount" gorm:"not null"`
	Message   string         `json:"message" gorm:"type:text"`
	Anonymous bool           `json:"anonymous" gorm:"default:false"`
	Timestamp time.Time      `json:"timestamp"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Project CharityProject `json:"project" gorm:"foreignKey:ProjectID"`
}

// User represents a user in the system
type User struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	WalletAddress string         `json:"wallet_address" gorm:"uniqueIndex;not null"`
	Username      string         `json:"username"`
	Email         string         `json:"email"`
	Password      string         `json:"-" gorm:"not null"`
	APIKey        string         `json:"api_key" gorm:"uniqueIndex"`
	Profile       string         `json:"profile" gorm:"type:jsonb"`
	VotingWeight  string         `json:"voting_weight"`
	TotalDonated  string         `json:"total_donated"`
	DonationCount uint           `json:"donation_count"`
	Verified      bool           `json:"verified" gorm:"default:false"`
	LastLogin     *time.Time     `json:"last_login"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relations
	Grants    []Grant    `json:"grants" gorm:"foreignKey:Applicant;references:WalletAddress"`
	Votes     []Vote     `json:"votes" gorm:"foreignKey:Voter;references:WalletAddress"`
	Donations []Donation `json:"donations" gorm:"foreignKey:Donor;references:WalletAddress"`
}
