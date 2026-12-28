package db

import (
	"time"
)

// Account represents a financial account
type Account struct {
	ID           int64
	Name         string
	Type         string // checking, savings, credit, brokerage, 401k, roth_ira, hsa
	Institution  string
	Balance      float64
	PlaidEnabled bool
	PlaidID      *string
	LastSynced   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Category represents a budget category
type Category struct {
	ID            int64
	Name          string
	Type          string // needs, wants, savings
	MonthlyBudget float64
	Color         string
	Icon          *string
	CreatedAt     time.Time
}

// Subcategory represents a budget subcategory
type Subcategory struct {
	ID            int64
	CategoryID    int64
	Name          string
	MonthlyBudget *float64
	CreatedAt     time.Time
}

// Transaction represents a financial transaction
type Transaction struct {
	ID            int64
	AccountID     int64
	Date          time.Time
	Amount        float64
	Description   string
	Merchant      *string
	CategoryID    *int64
	SubcategoryID *int64
	IsRecurring   bool
	IsTransfer    bool
	PlaidID       *string
	Notes         *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Budget represents monthly budget tracking
type Budget struct {
	ID            int64
	Month         string // YYYY-MM
	CategoryID    int64
	PlannedAmount float64
	ActualAmount  float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Goal represents a financial goal
type Goal struct {
	ID            int64
	Name          string
	TargetAmount  float64
	CurrentAmount float64
	TargetDate    *time.Time
	Priority      int
	Recurring     *string // monthly, yearly, or nil
	AccountID     *int64
	Status        string // active, paused, completed
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Holding represents an investment holding
type Holding struct {
	ID           int64
	AccountID    int64
	Symbol       string
	Name         *string
	Shares       float64
	CostBasis    *float64
	CurrentPrice *float64
	CurrentValue *float64
	AssetClass   *string
	LastUpdated  time.Time
}

// TargetAllocation represents target asset allocation
type TargetAllocation struct {
	ID            int64
	AssetClass    string
	TargetPercent float64
}

// NetWorthSnapshot represents a point-in-time net worth snapshot
type NetWorthSnapshot struct {
	ID               int64
	Date             time.Time
	TotalAssets      float64
	TotalLiabilities float64
	NetWorth         float64
	Breakdown        *string // JSON
	CreatedAt        time.Time
}

// Alert represents a notification alert
type Alert struct {
	ID             int64
	Type           string // budget_warning, budget_exceeded, large_transaction, etc.
	Severity       string // info, warning, error
	Message        string
	Data           *string // JSON
	Acknowledged   bool
	DiscordSent    bool
	CreatedAt      time.Time
	AcknowledgedAt *time.Time
}

// Config represents a configuration key-value pair
type Config struct {
	Key       string
	Value     string
	UpdatedAt time.Time
}

// BudgetSummary is a combined view for budget display
type BudgetSummary struct {
	Category       string
	Type           string
	Planned        float64
	Actual         float64
	Remaining      float64
	PercentUsed    float64
	Color          string
	Subcategories  []SubcategorySummary
}

// SubcategorySummary shows spending by subcategory
type SubcategorySummary struct {
	Name   string
	Amount float64
}

// GoalProgress tracks goal completion
type GoalProgress struct {
	Name           string
	TargetAmount   float64
	CurrentAmount  float64
	PercentComplete float64
	Priority       int
	Status         string
}

// AllocationSummary shows current vs target allocation
type AllocationSummary struct {
	AssetClass    string
	TargetPercent float64
	ActualPercent float64
	ActualValue   float64
	Drift         float64 // Positive = over target, negative = under
}
