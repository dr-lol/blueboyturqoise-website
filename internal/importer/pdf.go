package importer

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// PDFFormat represents the type of Chase PDF statement
type PDFFormat int

const (
	PDFFormatUnknown PDFFormat = iota
	PDFFormatChaseCreditCard
	PDFFormatChaseChecking
)

// ParsePDF extracts transactions from a Chase PDF statement
func ParsePDF(filepath string) ([]Transaction, error) {
	content, err := extractPDFText(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to extract PDF text: %w", err)
	}

	// Detect format
	format := detectPDFFormat(content)
	if format == PDFFormatUnknown {
		return nil, fmt.Errorf("unrecognized PDF format")
	}

	// Extract statement year from filename or content
	year := extractStatementYear(filepath, content)

	switch format {
	case PDFFormatChaseCreditCard:
		return parseChaseCreditCard(content, year)
	case PDFFormatChaseChecking:
		return parseChaseChecking(content, year)
	default:
		return nil, fmt.Errorf("unsupported PDF format")
	}
}

func extractPDFText(filePath string) (string, error) {
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			continue
		}
		buf.WriteString(text)
		buf.WriteString("\n")
	}

	return buf.String(), nil
}

func detectPDFFormat(content string) PDFFormat {
	upper := strings.ToUpper(content)

	// Chase checking has "CHECKING SUMMARY" or "DEPOSITS AND ADDITIONS"
	if strings.Contains(upper, "CHECKING SUMMARY") || strings.Contains(upper, "DEPOSITS AND ADDITIONS") {
		return PDFFormatChaseChecking
	}

	// Chase credit card indicators
	// Look for "Account Number: XXXX XXXX XXXX" pattern typical of credit cards
	if strings.Contains(upper, "ACCOUNT NUMBER:") && strings.Contains(upper, "XXXX XXXX XXXX") {
		return PDFFormatChaseCreditCard
	}

	// Look for credit card specific terms
	if strings.Contains(upper, "CREDIT LIMIT") || strings.Contains(upper, "AVAILABLE CREDIT") {
		return PDFFormatChaseCreditCard
	}

	// Look for transaction patterns
	// Credit card: MM/DD followed by description and amount
	ccPattern := regexp.MustCompile(`\d{1,2}/\d{1,2}\s+[A-Z].+\d+\.\d{2}`)
	if ccPattern.MatchString(content) {
		// Check for typical credit card markers
		if strings.Contains(upper, "PAYMENT THANK YOU") || strings.Contains(upper, "PURCHASES") {
			return PDFFormatChaseCreditCard
		}
	}

	return PDFFormatUnknown
}

func extractStatementYear(filePath string, content string) int {
	// Try to extract from filename: 20261207-statements-5744-.pdf
	base := filepath.Base(filePath)
	if len(base) >= 8 {
		if year, err := strconv.Atoi(base[:4]); err == nil && year >= 2020 && year <= 2030 {
			return year
		}
	}

	// Try to find year in content (e.g., "12/07/26" or "Statement Date: 12/07/26")
	// Look for patterns like "11/08/26 - 12/07/26"
	re := regexp.MustCompile(`(\d{1,2}/\d{1,2}/(\d{2,4}))`)
	matches := re.FindAllStringSubmatch(content, -1)
	for _, m := range matches {
		if len(m) >= 3 {
			yearStr := m[2]
			if len(yearStr) == 2 {
				year, _ := strconv.Atoi(yearStr)
				if year >= 20 && year <= 30 {
					return 2000 + year
				}
			} else if len(yearStr) == 4 {
				year, _ := strconv.Atoi(yearStr)
				return year
			}
		}
	}

	// Default to current year
	return time.Now().Year()
}

func parseChaseCreditCard(content string, year int) ([]Transaction, error) {
	var transactions []Transaction

	// Transaction pattern: MM/DD followed by description then amount (may not have space before amount)
	// Examples from actual PDF extraction:
	//   11/06     QDOBA 2546 LOUISVILLE KY24.43
	//   11/07     Payment Thank You-Mobile-1,739.83
	//   11/06 QDOBA 2546 LOUISVILLE KY 24.43 (with space)
	// Pattern: date, spaces, description (letters/chars), amount at end
	txPattern := regexp.MustCompile(`(\d{1,2}/\d{1,2})\s+(.+?)([-]?[\d,]+\.\d{2})`)

	matches := txPattern.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) < 4 {
			continue
		}

		dateStr := match[1]
		description := strings.TrimSpace(match[2])
		amountStr := match[3]

		// Skip headers and non-transaction lines
		upper := strings.ToUpper(description)
		if strings.HasPrefix(upper, "PAYMENT DUE") ||
			strings.HasPrefix(upper, "NEW BALANCE") ||
			strings.HasPrefix(upper, "MINIMUM PAYMENT") ||
			strings.Contains(upper, "CREDIT LIMIT") ||
			strings.Contains(upper, "AVAILABLE CREDIT") ||
			strings.Contains(upper, "OPENING/CLOSING DATE") ||
			strings.Contains(upper, "PREVIOUS BALANCE") ||
			strings.Contains(upper, "TOTAL FEES") ||
			strings.Contains(upper, "TOTAL INTEREST") ||
			strings.Contains(upper, "ANNUAL PERCENTAGE") ||
			len(description) < 3 {
			continue
		}

		tx, err := createTransaction(dateStr, description, amountStr, year)
		if err != nil {
			continue
		}
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func parseChaseChecking(content string, year int) ([]Transaction, error) {
	var transactions []Transaction

	// In Chase checking PDFs, data appears as: DATE\nDESCRIPTION\nAMOUNT
	// We need to parse them as groups of three values
	// Pattern: MM/DD on its own line, followed by description, then $amount

	// Split by newlines and process
	lines := strings.Split(content, "\n")

	// Also track sections
	currentSection := ""

	// Look for date + description + amount patterns
	// A date line is just MM/DD
	datePattern := regexp.MustCompile(`^(\d{1,2}/\d{1,2})$`)
	amountPattern := regexp.MustCompile(`^\$?([\d,]+\.\d{2})$`)

	for i := 0; i < len(lines)-2; i++ {
		line := strings.TrimSpace(lines[i])
		upper := strings.ToUpper(line)

		// Track sections
		if strings.Contains(upper, "DEPOSITS AND ADDITIONS") {
			currentSection = "deposits"
			continue
		}
		if strings.Contains(upper, "ATM & DEBIT CARD WITHDRAWALS") {
			currentSection = "atm"
			continue
		}
		if strings.Contains(upper, "ELECTRONIC WITHDRAWALS") {
			currentSection = "electronic"
			continue
		}
		if strings.HasPrefix(upper, "FEES") && !strings.Contains(upper, "SERVICE FEE") && len(upper) < 10 {
			currentSection = "fees"
			continue
		}
		if strings.Contains(upper, "IN CASE OF ERRORS") || strings.Contains(upper, "THIS PAGE") {
			currentSection = ""
			continue
		}

		if currentSection == "" {
			continue
		}

		// Look for date pattern
		dateMatch := datePattern.FindStringSubmatch(line)
		if dateMatch == nil {
			continue
		}

		dateStr := dateMatch[1]

		// Look ahead for description and amount
		// Description can span multiple lines, amount should be a numeric line
		var description string
		var amountStr string
		j := i + 1

		// Collect description lines until we hit an amount
		for j < len(lines) {
			nextLine := strings.TrimSpace(lines[j])
			amountMatch := amountPattern.FindStringSubmatch(nextLine)

			if amountMatch != nil {
				amountStr = amountMatch[1]
				break
			}

			// Skip empty lines or headers
			if nextLine == "" || nextLine == "DATE" || nextLine == "DESCRIPTION" || nextLine == "AMOUNT" {
				j++
				continue
			}

			// This is part of the description
			if description != "" {
				description += " "
			}
			description += nextLine
			j++

			// Safety limit
			if j > i+10 {
				break
			}
		}

		if description == "" || amountStr == "" {
			continue
		}

		// Skip total lines
		upperDesc := strings.ToUpper(description)
		if strings.HasPrefix(upperDesc, "TOTAL") || strings.Contains(upperDesc, "BEGINNING BALANCE") {
			continue
		}

		tx, err := createTransaction(dateStr, description, amountStr, year)
		if err != nil {
			continue
		}

		// Adjust sign based on section
		switch currentSection {
		case "deposits":
			// Positive
		case "atm", "electronic", "fees":
			// Negative
			tx.Amount = -tx.Amount
		}

		transactions = append(transactions, tx)
	}

	return transactions, nil
}

func createTransaction(dateStr, description, amountStr string, year int) (Transaction, error) {
	tx := Transaction{
		Raw: make(map[string]string),
	}

	// Parse date (MM/DD format, add year)
	parts := strings.Split(dateStr, "/")
	if len(parts) != 2 {
		return tx, fmt.Errorf("invalid date format: %s", dateStr)
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil {
		return tx, err
	}
	day, err := strconv.Atoi(parts[1])
	if err != nil {
		return tx, err
	}

	// Handle year boundary (December statement may have November transactions)
	tx.Date = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)

	// Parse amount
	amountStr = strings.ReplaceAll(amountStr, "$", "")
	amountStr = strings.ReplaceAll(amountStr, ",", "")
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return tx, err
	}
	tx.Amount = amount

	// Clean description
	tx.Description = cleanDescription(description)

	// Store raw values
	tx.Raw["date"] = dateStr
	tx.Raw["description"] = description
	tx.Raw["amount"] = amountStr

	return tx, nil
}

func cleanDescription(desc string) string {
	// Remove extra whitespace
	desc = strings.Join(strings.Fields(desc), " ")

	// Remove card numbers from checking statements (e.g., "Card 0425")
	cardPattern := regexp.MustCompile(`\s+Card\s+\d{4}$`)
	desc = cardPattern.ReplaceAllString(desc, "")

	return strings.TrimSpace(desc)
}

// DetectPDFAccount tries to identify the account from PDF filename
// Returns account suffix (e.g., "5744" or "4990")
func DetectPDFAccount(filePath string) string {
	base := filepath.Base(filePath)
	// Pattern: 20261207-statements-5744-.pdf
	re := regexp.MustCompile(`statements-(\d{4})-`)
	match := re.FindStringSubmatch(base)
	if len(match) >= 2 {
		return match[1]
	}
	return ""
}

// PDFImportStats holds statistics about a PDF import
type PDFImportStats struct {
	Filename     string
	AccountSuffix string
	Format       string
	Year         int
	Transactions int
	TotalDebits  float64
	TotalCredits float64
	DateRange    string
}

func (s PDFImportStats) String() string {
	return fmt.Sprintf(`PDF Import: %s
  Account:      ...%s
  Format:       %s
  Year:         %d
  Transactions: %d
  Total debits: $%.2f
  Total credits: $%.2f
  Date range:   %s`,
		s.Filename, s.AccountSuffix, s.Format, s.Year,
		s.Transactions, s.TotalDebits, s.TotalCredits, s.DateRange)
}

// AnalyzePDF returns stats about a PDF without importing
func AnalyzePDF(filePath string) (*PDFImportStats, error) {
	content, err := extractPDFText(filePath)
	if err != nil {
		return nil, err
	}

	format := detectPDFFormat(content)
	year := extractStatementYear(filePath, content)

	var transactions []Transaction
	var formatName string

	switch format {
	case PDFFormatChaseCreditCard:
		formatName = "Chase Credit Card"
		transactions, _ = parseChaseCreditCard(content, year)
	case PDFFormatChaseChecking:
		formatName = "Chase Checking"
		transactions, _ = parseChaseChecking(content, year)
	default:
		return nil, fmt.Errorf("unrecognized format")
	}

	stats := &PDFImportStats{
		Filename:      filepath.Base(filePath),
		AccountSuffix: DetectPDFAccount(filePath),
		Format:        formatName,
		Year:          year,
		Transactions:  len(transactions),
	}

	var minDate, maxDate time.Time
	for _, tx := range transactions {
		if tx.Amount < 0 {
			stats.TotalDebits += -tx.Amount
		} else {
			stats.TotalCredits += tx.Amount
		}
		if minDate.IsZero() || tx.Date.Before(minDate) {
			minDate = tx.Date
		}
		if maxDate.IsZero() || tx.Date.After(maxDate) {
			maxDate = tx.Date
		}
	}

	if !minDate.IsZero() && !maxDate.IsZero() {
		stats.DateRange = fmt.Sprintf("%s to %s", minDate.Format("Jan 2"), maxDate.Format("Jan 2, 2006"))
	}

	return stats, nil
}
