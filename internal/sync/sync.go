package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type SyncResult struct {
	AccountsUpdated  int              `json:"accountsUpdated"`
	AccountBalances  []AccountBalance `json:"accountBalances"`
	FilesImported    int              `json:"filesImported"`
	ImportedFiles    []string         `json:"importedFiles"`
	PendingFiles     []string         `json:"pendingFiles"`
	TransactionsNew  int              `json:"transactionsNew"`
	Errors           []string         `json:"errors"`
	NetWorth         float64          `json:"netWorth"`
	TotalDebt        float64          `json:"totalDebt"`
}

type AccountBalance struct {
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

// SyncBillsDoc reads the Bills.xlsx file and extracts account balances
func SyncBillsDoc(billsPath string) (*SyncResult, error) {
	result := &SyncResult{
		AccountBalances: []AccountBalance{},
		ImportedFiles:   []string{},
		PendingFiles:    []string{},
		Errors:          []string{},
	}

	f, err := excelize.OpenFile(billsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Bills.xlsx: %w", err)
	}
	defer f.Close()

	// Get the first sheet
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found in Bills.xlsx")
	}
	sheet := sheets[0]

	// Read all rows
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}

	// Parse account balances - look for specific patterns
	// Based on the Bills.xlsx structure:
	// Chase is around row 25, col F
	// 401k is around row 26, col F
	// Stocks is around row 27, col F
	// etc.

	accounts := map[string]float64{}

	for i, row := range rows {
		if len(row) < 7 {
			continue
		}

		// Look for account labels and values
		for j, cell := range row {
			cell = strings.TrimSpace(cell)

			// Match account names and get adjacent value
			switch strings.ToLower(cell) {
			case "chase":
				if j+1 < len(row) {
					accounts["Chase Checking"] = parseAmount(row[j+1])
				}
			case "401k":
				if j+1 < len(row) {
					accounts["Voya 401k"] = parseAmount(row[j+1])
				}
			case "stocks":
				if j+1 < len(row) {
					accounts["Robinhood"] = parseAmount(row[j+1])
				}
			case "roth ira":
				if j+1 < len(row) {
					accounts["Betterment Roth IRA"] = parseAmount(row[j+1])
				}
			case "sofi":
				if j+1 < len(row) {
					accounts["SoFi Savings"] = parseAmount(row[j+1])
				}
			case "hsa":
				if j+1 < len(row) {
					accounts["Betterment HSA"] = parseAmount(row[j+1])
				}
			}

			// Also look for "Total debt" and "Net" patterns
			if strings.Contains(strings.ToLower(cell), "total debt") {
				if j+1 < len(row) {
					result.TotalDebt = parseAmount(row[j+1])
				}
			}
		}

		// Debug: print rows with financial data
		_ = i
	}

	// If we didn't find accounts by label, try positional parsing
	// Based on observed structure: Row 25-30, Column F (index 5) has balances
	if len(accounts) == 0 {
		// Fallback: scan for dollar amounts with known patterns
		for _, row := range rows {
			rowStr := strings.Join(row, " ")

			// Look for specific account patterns
			if strings.Contains(rowStr, "Chase") && strings.Contains(rowStr, "$") {
				re := regexp.MustCompile(`\$\s*([\d,]+\.?\d*)`)
				matches := re.FindStringSubmatch(rowStr)
				if len(matches) > 1 {
					accounts["Chase Checking"] = parseAmount(matches[1])
				}
			}
			if strings.Contains(rowStr, "401k") && strings.Contains(rowStr, "$") {
				re := regexp.MustCompile(`\$\s*([\d,]+\.?\d*)`)
				matches := re.FindStringSubmatch(rowStr)
				if len(matches) > 1 && parseAmount(matches[1]) > 10000 {
					accounts["Voya 401k"] = parseAmount(matches[1])
				}
			}
		}
	}

	// Convert to result
	var totalAssets float64
	for name, balance := range accounts {
		result.AccountBalances = append(result.AccountBalances, AccountBalance{
			Name:    name,
			Balance: balance,
		})
		totalAssets += balance
		result.AccountsUpdated++
	}

	result.NetWorth = totalAssets - result.TotalDebt

	return result, nil
}

// ScanImportFolder checks for new CSV/PDF files to import
func ScanImportFolder(importPath string) ([]string, error) {
	var pending []string

	entries, err := os.ReadDir(importPath)
	if err != nil {
		if os.IsNotExist(err) {
			return pending, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))

		// Skip temp files
		if strings.HasPrefix(name, "~$") || strings.HasPrefix(name, ".") {
			continue
		}

		if ext == ".csv" || ext == ".pdf" {
			pending = append(pending, name)
		}
	}

	return pending, nil
}

func parseAmount(s string) float64 {
	// Remove $, commas, spaces
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")

	val, _ := strconv.ParseFloat(s, 64)
	return val
}
