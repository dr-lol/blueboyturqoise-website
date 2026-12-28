package plaid

import (
	"database/sql"
	"strings"
	"time"
)

// LocalTransaction represents a transaction ready for database insertion
type LocalTransaction struct {
	AccountID   int64
	Date        time.Time
	Amount      float64 // Converted: negative = spending, positive = income
	Description string
	Merchant    *string
	CategoryID  *int64
	PlaidID     string
}

// CategoryMapping maps Plaid categories to local category IDs
type CategoryMapping struct {
	db *sql.DB
	// Cache of category name -> ID
	cache map[string]int64
}

// NewCategoryMapping creates a new category mapper
func NewCategoryMapping(db *sql.DB) *CategoryMapping {
	return &CategoryMapping{
		db:    db,
		cache: make(map[string]int64),
	}
}

// MapTransaction converts a Plaid transaction to a local transaction
func (cm *CategoryMapping) MapTransaction(pt PlaidTransaction, localAccountID int64) LocalTransaction {
	// Convert amount: Plaid uses positive for outflows, negative for inflows
	// We use negative for spending, positive for income
	amount := -pt.Amount

	lt := LocalTransaction{
		AccountID:   localAccountID,
		Date:        pt.Date,
		Amount:      amount,
		Description: pt.Name,
		PlaidID:     pt.TransactionID,
	}

	// Set merchant if available
	if pt.MerchantName != nil {
		lt.Merchant = pt.MerchantName
	}

	// Map category
	if catID := cm.MapCategory(pt); catID > 0 {
		lt.CategoryID = &catID
	}

	return lt
}

// MapCategory maps a Plaid transaction to a local category ID
func (cm *CategoryMapping) MapCategory(pt PlaidTransaction) int64 {
	// Merchant name overrides - fix known Plaid misclassifications
	if catID := cm.mapByMerchantName(pt); catID > 0 {
		return catID
	}

	// Try detailed category first
	if pt.DetailedCategory != "" {
		if catID := cm.mapDetailedCategory(pt.DetailedCategory); catID > 0 {
			return catID
		}
	}

	// Fall back to primary category
	if pt.Category != "" {
		if catID := cm.mapPrimaryCategory(pt.Category); catID > 0 {
			return catID
		}
	}

	return 0 // Uncategorized
}

// mapByMerchantName handles merchant-specific overrides for known Plaid misclassifications
func (cm *CategoryMapping) mapByMerchantName(pt PlaidTransaction) int64 {
	name := strings.ToUpper(pt.Name)

	var localName string
	switch {
	// Synchrony Bank is a store credit card company (Amazon, Lowe's, etc.)
	// Plaid sometimes misclassifies these as car loans
	case strings.Contains(name, "SYNCHRONY BANK"):
		localName = "CC Payment"

	// Add other merchant overrides here as needed

	default:
		return 0
	}

	return cm.getCategoryID(localName)
}

// mapDetailedCategory maps Plaid's personal_finance_category.detailed to local category
func (cm *CategoryMapping) mapDetailedCategory(detailed string) int64 {
	// Plaid detailed categories are like "FOOD_AND_DRINK_RESTAURANTS"
	detailed = strings.ToUpper(detailed)

	var localName string
	switch {
	// Food & Dining
	case strings.HasPrefix(detailed, "FOOD_AND_DRINK_RESTAURANTS"):
		localName = "Dining Out"
	case strings.HasPrefix(detailed, "FOOD_AND_DRINK_GROCERIES"):
		localName = "Groceries"
	case strings.HasPrefix(detailed, "FOOD_AND_DRINK_COFFEE"):
		localName = "Dining Out"
	case strings.HasPrefix(detailed, "FOOD_AND_DRINK"):
		localName = "Dining Out"

	// Transportation
	case strings.HasPrefix(detailed, "TRANSPORTATION_GAS"):
		localName = "Transportation"
	case strings.HasPrefix(detailed, "TRANSPORTATION_PUBLIC"):
		localName = "Transportation"
	case strings.HasPrefix(detailed, "TRANSPORTATION_PARKING"):
		localName = "Transportation"
	case strings.HasPrefix(detailed, "TRANSPORTATION_RIDESHARE"):
		localName = "Transportation"
	case strings.HasPrefix(detailed, "TRANSPORTATION"):
		localName = "Transportation"

	// Rent & Utilities
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES_RENT"):
		localName = "Rent"
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES_ELECTRIC"):
		localName = "Utilities"
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES_GAS"):
		localName = "Utilities"
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES_INTERNET"):
		localName = "Internet"
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES_PHONE"):
		localName = "Phone"
	case strings.HasPrefix(detailed, "RENT_AND_UTILITIES"):
		localName = "Utilities"

	// Entertainment
	case strings.HasPrefix(detailed, "ENTERTAINMENT_MUSIC"):
		localName = "Subscriptions"
	case strings.HasPrefix(detailed, "ENTERTAINMENT_TV"):
		localName = "Subscriptions"
	case strings.HasPrefix(detailed, "ENTERTAINMENT_GAMES"):
		localName = "Entertainment"
	case strings.HasPrefix(detailed, "ENTERTAINMENT"):
		localName = "Entertainment"

	// Shopping
	case strings.HasPrefix(detailed, "GENERAL_MERCHANDISE_CLOTHING"):
		localName = "Shopping"
	case strings.HasPrefix(detailed, "GENERAL_MERCHANDISE_ELECTRONICS"):
		localName = "Shopping"
	case strings.HasPrefix(detailed, "GENERAL_MERCHANDISE"):
		localName = "Shopping"

	// Healthcare
	case strings.HasPrefix(detailed, "MEDICAL_HEALTH_CARE"):
		localName = "Medical"
	case strings.HasPrefix(detailed, "MEDICAL"):
		localName = "Medical"

	// Personal Care
	case strings.HasPrefix(detailed, "PERSONAL_CARE"):
		localName = "Personal Care"

	// Subscriptions
	case strings.HasPrefix(detailed, "GENERAL_SERVICES_STREAMING"):
		localName = "Subscriptions"

	// Income
	case strings.HasPrefix(detailed, "INCOME_WAGES"):
		localName = "Income"
	case strings.HasPrefix(detailed, "INCOME_DIVIDENDS"):
		localName = "Income"
	case strings.HasPrefix(detailed, "INCOME"):
		localName = "Income"

	// Transfers
	case strings.HasPrefix(detailed, "TRANSFER_IN"):
		localName = "Transfer"
	case strings.HasPrefix(detailed, "TRANSFER_OUT"):
		localName = "Transfer"
	case strings.HasPrefix(detailed, "TRANSFER"):
		localName = "Transfer"

	// Loan payments - distinguish by loan type
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS_CREDIT_CARD_PAYMENT"):
		localName = "CC Payment"
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS_CAR_PAYMENT"):
		localName = "Car Payment"
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS_MORTGAGE"):
		localName = "Debt" // Could create "Mortgage" category
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS_STUDENT_LOAN"):
		localName = "Debt" // Could create "Student Loan" category
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS_PERSONAL_LOAN"):
		localName = "Debt"
	case strings.HasPrefix(detailed, "LOAN_PAYMENTS"):
		localName = "Debt" // Generic fallback for other loan types

	// Bank fees
	case strings.HasPrefix(detailed, "BANK_FEES"):
		localName = "Fees"
	}

	if localName == "" {
		return 0
	}

	return cm.getCategoryID(localName)
}

// mapPrimaryCategory maps Plaid's primary category to local category
func (cm *CategoryMapping) mapPrimaryCategory(primary string) int64 {
	var localName string

	switch strings.ToLower(primary) {
	case "food and drink":
		localName = "Dining Out"
	case "shops":
		localName = "Shopping"
	case "travel":
		localName = "Transportation"
	case "transfer":
		localName = "Transfer"
	case "payment":
		localName = "CC Payment"
	case "recreation":
		localName = "Entertainment"
	}

	if localName == "" {
		return 0
	}

	return cm.getCategoryID(localName)
}

// getCategoryID looks up a category ID by name, with caching
func (cm *CategoryMapping) getCategoryID(name string) int64 {
	// Check cache first
	if id, ok := cm.cache[name]; ok {
		return id
	}

	// Query database
	var id int64
	err := cm.db.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(&id)
	if err != nil {
		return 0
	}

	// Cache and return
	cm.cache[name] = id
	return id
}

// MapAccountType converts Plaid account type/subtype to local account type
func MapAccountType(plaidType, plaidSubtype string) string {
	switch plaidType {
	case "depository":
		switch plaidSubtype {
		case "checking":
			return "checking"
		case "savings":
			return "savings"
		default:
			return "checking"
		}
	case "credit":
		return "credit"
	case "investment":
		switch plaidSubtype {
		case "401k":
			return "401k"
		case "ira", "roth":
			return "roth_ira"
		default:
			return "brokerage"
		}
	default:
		return "checking"
	}
}
