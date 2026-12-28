package importer

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Transaction represents a parsed transaction from CSV
type Transaction struct {
	Date        time.Time
	Description string
	Amount      float64
	Category    string // May be provided by bank
	Type        string // Debit/Credit
	Balance     float64
	Raw         map[string]string // Original CSV fields
}

// BankFormat defines how to parse a specific bank's CSV
type BankFormat struct {
	Name           string
	DateColumn     string
	DateFormat     string
	DescColumn     string
	AmountColumn   string   // Single amount column (negative = debit)
	DebitColumn    string   // Separate debit column
	CreditColumn   string   // Separate credit column
	CategoryColumn string   // Optional category from bank
	BalanceColumn  string   // Optional balance column
	SkipRows       int      // Header rows to skip
	HasHeader      bool
}

// Known bank formats
var BankFormats = map[string]BankFormat{
	"chase": {
		Name:         "Chase",
		DateColumn:   "Transaction Date",
		DateFormat:   "01/02/2006",
		DescColumn:   "Description",
		AmountColumn: "Amount",
		CategoryColumn: "Category",
		BalanceColumn: "Balance",
		HasHeader:    true,
	},
	"chase_credit": {
		Name:         "Chase Credit Card",
		DateColumn:   "Transaction Date",
		DateFormat:   "01/02/2006",
		DescColumn:   "Description",
		AmountColumn: "Amount",
		CategoryColumn: "Category",
		HasHeader:    true,
	},
	"sofi": {
		Name:         "SoFi",
		DateColumn:   "Date",
		DateFormat:   "2006-01-02",
		DescColumn:   "Description",
		AmountColumn: "Amount",
		HasHeader:    true,
	},
	"sofi_alt": {
		Name:         "SoFi (Alternative)",
		DateColumn:   "Posted Date",
		DateFormat:   "01/02/2006",
		DescColumn:   "Description",
		DebitColumn:  "Debit",
		CreditColumn: "Credit",
		BalanceColumn: "Balance",
		HasHeader:    true,
	},
	"generic": {
		Name:         "Generic",
		DateColumn:   "Date",
		DateFormat:   "01/02/2006",
		DescColumn:   "Description",
		AmountColumn: "Amount",
		HasHeader:    true,
	},
}

// ParseCSV reads a CSV file and returns transactions
func ParseCSV(filepath string, format BankFormat) ([]Transaction, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allow variable fields
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("empty CSV file")
	}

	// Build header map
	headerMap := make(map[string]int)
	headerRow := 0
	if format.SkipRows > 0 {
		headerRow = format.SkipRows
	}

	if format.HasHeader && len(records) > headerRow {
		for i, col := range records[headerRow] {
			headerMap[strings.TrimSpace(col)] = i
		}
	}

	var transactions []Transaction
	startRow := headerRow
	if format.HasHeader {
		startRow = headerRow + 1
	}

	for i := startRow; i < len(records); i++ {
		row := records[i]
		if len(row) == 0 || (len(row) == 1 && row[0] == "") {
			continue // Skip empty rows
		}

		tx, err := parseRow(row, headerMap, format)
		if err != nil {
			// Log warning but continue
			fmt.Printf("Warning: skipping row %d: %v\n", i+1, err)
			continue
		}

		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func parseRow(row []string, headerMap map[string]int, format BankFormat) (Transaction, error) {
	tx := Transaction{
		Raw: make(map[string]string),
	}

	// Store raw values
	for col, idx := range headerMap {
		if idx < len(row) {
			tx.Raw[col] = row[idx]
		}
	}

	// Parse date
	dateIdx, ok := headerMap[format.DateColumn]
	if !ok {
		return tx, fmt.Errorf("date column '%s' not found", format.DateColumn)
	}
	if dateIdx >= len(row) {
		return tx, fmt.Errorf("date column index out of range")
	}

	dateStr := strings.TrimSpace(row[dateIdx])
	date, err := parseDate(dateStr, format.DateFormat)
	if err != nil {
		return tx, fmt.Errorf("failed to parse date '%s': %w", dateStr, err)
	}
	tx.Date = date

	// Parse description
	descIdx, ok := headerMap[format.DescColumn]
	if !ok {
		return tx, fmt.Errorf("description column '%s' not found", format.DescColumn)
	}
	if descIdx < len(row) {
		tx.Description = strings.TrimSpace(row[descIdx])
	}

	// Parse amount
	if format.AmountColumn != "" {
		amtIdx, ok := headerMap[format.AmountColumn]
		if ok && amtIdx < len(row) {
			amt, err := parseAmount(row[amtIdx])
			if err == nil {
				tx.Amount = amt
			}
		}
	} else if format.DebitColumn != "" && format.CreditColumn != "" {
		// Separate debit/credit columns
		debitIdx := headerMap[format.DebitColumn]
		creditIdx := headerMap[format.CreditColumn]

		if debitIdx < len(row) {
			debit, _ := parseAmount(row[debitIdx])
			if debit != 0 {
				tx.Amount = -debit // Debits are negative
				tx.Type = "Debit"
			}
		}
		if creditIdx < len(row) {
			credit, _ := parseAmount(row[creditIdx])
			if credit != 0 {
				tx.Amount = credit
				tx.Type = "Credit"
			}
		}
	}

	// Parse optional category
	if format.CategoryColumn != "" {
		catIdx, ok := headerMap[format.CategoryColumn]
		if ok && catIdx < len(row) {
			tx.Category = strings.TrimSpace(row[catIdx])
		}
	}

	// Parse optional balance
	if format.BalanceColumn != "" {
		balIdx, ok := headerMap[format.BalanceColumn]
		if ok && balIdx < len(row) {
			bal, _ := parseAmount(row[balIdx])
			tx.Balance = bal
		}
	}

	return tx, nil
}

func parseDate(s string, format string) (time.Time, error) {
	s = strings.TrimSpace(s)

	// Try the specified format first
	if t, err := time.Parse(format, s); err == nil {
		return t, nil
	}

	// Try common formats
	formats := []string{
		"01/02/2006",
		"1/2/2006",
		"2006-01-02",
		"01-02-2006",
		"Jan 2, 2006",
		"January 2, 2006",
		"2006/01/02",
	}

	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", s)
}

func parseAmount(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}

	// Remove currency symbols and commas
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)

	// Handle parentheses as negative (accounting format)
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = "-" + s[1:len(s)-1]
	}

	return strconv.ParseFloat(s, 64)
}

// DetectFormat tries to identify the bank format from CSV headers
func DetectFormat(filepath string) (BankFormat, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return BankFormat{}, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true

	// Read first row (header)
	header, err := reader.Read()
	if err != nil {
		return BankFormat{}, err
	}

	headerStr := strings.ToLower(strings.Join(header, ","))

	// Check for Chase
	if strings.Contains(headerStr, "transaction date") && strings.Contains(headerStr, "post date") {
		return BankFormats["chase_credit"], nil
	}
	if strings.Contains(headerStr, "transaction date") && strings.Contains(headerStr, "description") {
		return BankFormats["chase"], nil
	}

	// Check for SoFi
	if strings.Contains(headerStr, "posted date") && strings.Contains(headerStr, "debit") {
		return BankFormats["sofi_alt"], nil
	}
	if strings.Contains(headerStr, "date") && strings.Contains(headerStr, "description") && strings.Contains(headerStr, "amount") {
		// Could be SoFi or generic
		return BankFormats["sofi"], nil
	}

	// Fall back to generic
	return BankFormats["generic"], nil
}

// ImportStats holds statistics about an import
type ImportStats struct {
	TotalRows    int
	Imported     int
	Skipped      int
	Duplicates   int
	Errors       int
	DateRange    string
	TotalDebits  float64
	TotalCredits float64
}

func (s ImportStats) String() string {
	return fmt.Sprintf(`Import Statistics:
  Total rows:    %d
  Imported:      %d
  Skipped:       %d
  Duplicates:    %d
  Errors:        %d
  Date range:    %s
  Total debits:  $%.2f
  Total credits: $%.2f`,
		s.TotalRows, s.Imported, s.Skipped, s.Duplicates, s.Errors,
		s.DateRange, s.TotalDebits, s.TotalCredits)
}
