package importer

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ImportService handles importing transactions from CSV files
type ImportService struct {
	db          *sql.DB
	categorizer *Categorizer
}

// NewImportService creates a new import service
func NewImportService(db *sql.DB) (*ImportService, error) {
	cat, err := NewCategorizer(db)
	if err != nil {
		return nil, err
	}

	return &ImportService{
		db:          db,
		categorizer: cat,
	}, nil
}

// ImportFile imports transactions from a CSV file
func (s *ImportService) ImportFile(filepath string, accountID int64, format *BankFormat) (*ImportStats, error) {
	// Auto-detect format if not specified
	var bankFmt BankFormat
	if format != nil {
		bankFmt = *format
	} else {
		detected, err := DetectFormat(filepath)
		if err != nil {
			return nil, err
		}
		bankFmt = detected
	}

	// Parse CSV
	transactions, err := ParseCSV(filepath, bankFmt)
	if err != nil {
		return nil, err
	}

	stats := &ImportStats{
		TotalRows: len(transactions),
	}

	var minDate, maxDate time.Time

	for _, tx := range transactions {
		// Generate hash for duplicate detection
		hash := generateHash(accountID, tx.Date, tx.Amount, tx.Description)

		// Check for duplicate
		var exists int
		err := s.db.QueryRow(`
			SELECT COUNT(*) FROM transactions
			WHERE account_id = ? AND date = ? AND amount = ? AND description = ?
		`, accountID, tx.Date.Format("2006-01-02"), tx.Amount, tx.Description).Scan(&exists)

		if err != nil {
			stats.Errors++
			continue
		}

		if exists > 0 {
			stats.Duplicates++
			continue
		}

		// Auto-categorize
		categoryID, subcategoryID := s.categorizer.Categorize(tx.Description)

		// If bank provided a category, try to map it
		if tx.Category != "" && categoryID == nil {
			categoryID = s.mapBankCategory(tx.Category)
		}

		// Determine if recurring (simple heuristic)
		isRecurring := isLikelyRecurring(tx.Description)

		// Insert transaction
		_, err = s.db.Exec(`
			INSERT INTO transactions (
				account_id, date, amount, description, merchant,
				category_id, subcategory_id, is_recurring, notes
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			accountID,
			tx.Date.Format("2006-01-02"),
			tx.Amount,
			tx.Description,
			extractMerchant(tx.Description),
			categoryID,
			subcategoryID,
			isRecurring,
			fmt.Sprintf("Imported from %s on %s. Hash: %s", bankFmt.Name, time.Now().Format("2006-01-02"), hash[:16]),
		)

		if err != nil {
			stats.Errors++
			continue
		}

		stats.Imported++

		// Track amounts
		if tx.Amount < 0 {
			stats.TotalDebits += -tx.Amount
		} else {
			stats.TotalCredits += tx.Amount
		}

		// Track date range
		if minDate.IsZero() || tx.Date.Before(minDate) {
			minDate = tx.Date
		}
		if maxDate.IsZero() || tx.Date.After(maxDate) {
			maxDate = tx.Date
		}
	}

	if !minDate.IsZero() && !maxDate.IsZero() {
		stats.DateRange = fmt.Sprintf("%s to %s", minDate.Format("Jan 2, 2006"), maxDate.Format("Jan 2, 2006"))
	}

	// Update account balance from latest transaction with balance
	s.updateAccountBalance(accountID, transactions)

	return stats, nil
}

func generateHash(accountID int64, date time.Time, amount float64, desc string) string {
	data := fmt.Sprintf("%d|%s|%.2f|%s", accountID, date.Format("2006-01-02"), amount, desc)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)
}

func (s *ImportService) mapBankCategory(bankCategory string) *int64 {
	// Map common bank category names to our categories
	mapping := map[string]string{
		"Food & Drink":     "Dining Out",
		"Groceries":        "Groceries",
		"Shopping":         "Shopping",
		"Entertainment":    "Entertainment",
		"Bills & Utilities": "Bills",
		"Gas":              "Transportation",
		"Travel":           "Travel",
		"Health & Wellness": "Healthcare",
		"Personal":         "Personal",
	}

	ourCategory, ok := mapping[bankCategory]
	if !ok {
		return nil
	}

	var id int64
	err := s.db.QueryRow("SELECT id FROM categories WHERE name = ?", ourCategory).Scan(&id)
	if err != nil {
		return nil
	}

	return &id
}

func (s *ImportService) updateAccountBalance(accountID int64, transactions []Transaction) {
	// Find the most recent transaction with a balance
	var latestBalance float64
	var latestDate time.Time

	for _, tx := range transactions {
		if tx.Balance != 0 {
			if tx.Date.After(latestDate) {
				latestDate = tx.Date
				latestBalance = tx.Balance
			}
		}
	}

	if latestBalance != 0 {
		s.db.Exec(`
			UPDATE accounts SET balance = ?, last_synced = CURRENT_TIMESTAMP
			WHERE id = ?
		`, latestBalance, accountID)
	}
}

func extractMerchant(description string) string {
	// Simple merchant extraction - take first few words
	desc := description

	// Remove common prefixes
	prefixes := []string{
		"POS PURCHASE", "DEBIT CARD", "CHECKCARD", "ACH",
		"RECURRING", "AUTOPAY", "BILL PAY", "ONLINE",
	}
	for _, p := range prefixes {
		if len(desc) > len(p) && desc[:len(p)] == p {
			desc = desc[len(p):]
		}
	}

	// Clean up
	desc = strings.TrimSpace(desc)

	// Take first 50 chars max
	if len(desc) > 50 {
		desc = desc[:50]
	}

	return desc
}

func isLikelyRecurring(description string) bool {
	keywords := []string{
		"RECURRING", "AUTOPAY", "SUBSCRIPTION", "MONTHLY",
		"NETFLIX", "SPOTIFY", "HULU", "DISNEY+", "AMAZON PRIME",
		"APPLE.COM/BILL", "GOOGLE *", "YOUTUBE PREMIUM",
		"INSURANCE", "GEICO", "STATE FARM", "PROGRESSIVE",
		"UTILITY", "ELECTRIC", "WATER", "GAS BILL",
		"RENT", "MORTGAGE",
	}

	upper := strings.ToUpper(description)
	for _, kw := range keywords {
		if strings.Contains(upper, kw) {
			return true
		}
	}

	return false
}

// GetUncategorized returns transactions without categories
func (s *ImportService) GetUncategorized(limit int) ([]struct {
	ID          int64
	Date        string
	Description string
	Amount      float64
	AccountName string
}, error) {
	rows, err := s.db.Query(`
		SELECT t.id, t.date, t.description, t.amount, a.name
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		WHERE t.category_id IS NULL
		ORDER BY t.date DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []struct {
		ID          int64
		Date        string
		Description string
		Amount      float64
		AccountName string
	}

	for rows.Next() {
		var r struct {
			ID          int64
			Date        string
			Description string
			Amount      float64
			AccountName string
		}
		if err := rows.Scan(&r.ID, &r.Date, &r.Description, &r.Amount, &r.AccountName); err != nil {
			continue
		}
		results = append(results, r)
	}

	return results, nil
}

// CategorizeTransaction manually categorizes a transaction
func (s *ImportService) CategorizeTransaction(txID, categoryID int64, subcategoryID *int64) error {
	_, err := s.db.Exec(`
		UPDATE transactions SET category_id = ?, subcategory_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, categoryID, subcategoryID, txID)
	return err
}

// ImportPDF imports transactions from a Chase PDF statement
func (s *ImportService) ImportPDF(filepath string, accountID int64) (*ImportStats, error) {
	// Parse PDF
	transactions, err := ParsePDF(filepath)
	if err != nil {
		return nil, err
	}

	stats := &ImportStats{
		TotalRows: len(transactions),
	}

	var minDate, maxDate time.Time

	for _, tx := range transactions {
		// Generate hash for duplicate detection
		hash := generateHash(accountID, tx.Date, tx.Amount, tx.Description)

		// Check for duplicate
		var exists int
		err := s.db.QueryRow(`
			SELECT COUNT(*) FROM transactions
			WHERE account_id = ? AND date = ? AND amount = ? AND description = ?
		`, accountID, tx.Date.Format("2006-01-02"), tx.Amount, tx.Description).Scan(&exists)

		if err != nil {
			stats.Errors++
			continue
		}

		if exists > 0 {
			stats.Duplicates++
			continue
		}

		// Auto-categorize
		categoryID, subcategoryID := s.categorizer.Categorize(tx.Description)

		// Determine if recurring
		isRecurring := isLikelyRecurring(tx.Description)

		// Insert transaction
		_, err = s.db.Exec(`
			INSERT INTO transactions (
				account_id, date, amount, description, merchant,
				category_id, subcategory_id, is_recurring, notes
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			accountID,
			tx.Date.Format("2006-01-02"),
			tx.Amount,
			tx.Description,
			extractMerchant(tx.Description),
			categoryID,
			subcategoryID,
			isRecurring,
			fmt.Sprintf("Imported from PDF on %s. Hash: %s", time.Now().Format("2006-01-02"), hash[:16]),
		)

		if err != nil {
			stats.Errors++
			continue
		}

		stats.Imported++

		// Track amounts
		if tx.Amount < 0 {
			stats.TotalDebits += -tx.Amount
		} else {
			stats.TotalCredits += tx.Amount
		}

		// Track date range
		if minDate.IsZero() || tx.Date.Before(minDate) {
			minDate = tx.Date
		}
		if maxDate.IsZero() || tx.Date.After(maxDate) {
			maxDate = tx.Date
		}
	}

	if !minDate.IsZero() && !maxDate.IsZero() {
		stats.DateRange = fmt.Sprintf("%s to %s", minDate.Format("Jan 2, 2006"), maxDate.Format("Jan 2, 2006"))
	}

	return stats, nil
}

