package plaid

import (
	"fmt"
	"time"
)

// PlaidItem represents a linked Plaid institution
type PlaidItem struct {
	ID                   int64
	ItemID               string
	AccessTokenEncrypted string
	InstitutionID        *string
	InstitutionName      *string
	SyncCursor           *string
	Status               string
	ErrorCode            *string
	ErrorMessage         *string
	ConsentExpiration    *time.Time
	LastSynced           *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// PlaidAccountLink maps a Plaid account to a local account
type PlaidAccountLink struct {
	ID               int64
	PlaidItemID      int64
	PlaidAccountID   string
	LocalAccountID   *int64
	AccountName      *string
	AccountType      *string
	AccountSubtype   *string
	Mask             *string
	CurrentBalance   *float64
	AvailableBalance *float64
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// SyncResult holds the result of a transaction sync
type SyncResult struct {
	Added    int
	Modified int
	Removed  int
	Errors   []error
}

// String returns a human-readable summary
func (s *SyncResult) String() string {
	return fmt.Sprintf("Added: %d, Modified: %d, Removed: %d", s.Added, s.Modified, s.Removed)
}

// LinkResult holds the result of a Plaid Link flow
type LinkResult struct {
	ItemID          string
	AccessToken     string
	InstitutionID   string
	InstitutionName string
	Accounts        []PlaidAccountInfo
}

// PlaidAccountInfo holds account info from Plaid Link
type PlaidAccountInfo struct {
	AccountID   string
	Name        string
	Type        string
	Subtype     string
	Mask        string
}
