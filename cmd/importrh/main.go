package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Holding struct {
	Symbol string
	Name   string
	Shares float64
}

func main() {
	// Parse Robinhood transaction history
	file, err := os.Open("docs/891087af-4788-59a8-aa54-17a492d13b63.csv")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allow variable fields
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Printf("Error reading CSV: %v\n", err)
		return
	}

	// Track holdings: symbol -> shares
	holdings := make(map[string]*Holding)

	fmt.Println("Processing Robinhood transactions...")
	for i, row := range records[1:] { // Skip header
		if len(row) < 7 {
			continue
		}

		symbol := strings.TrimSpace(row[3])
		desc := strings.TrimSpace(row[4])
		transCode := strings.TrimSpace(row[5])
		qtyStr := strings.TrimSpace(row[6])

		if symbol == "" || transCode == "" {
			continue
		}

		// Skip options (they have dates in symbol like "SPY 11/6/2026")
		if strings.Contains(symbol, "/") {
			continue
		}

		// Parse quantity
		qty := parseFloat(qtyStr)

		// Get or create holding
		if _, ok := holdings[symbol]; !ok {
			// Extract name from description
			name := symbol
			if idx := strings.Index(desc, "\n"); idx > 0 {
				name = strings.TrimSpace(desc[:idx])
			} else if desc != "" && !strings.Contains(desc, "Div") {
				name = desc
			}
			holdings[symbol] = &Holding{Symbol: symbol, Name: name, Shares: 0}
		}

		// Update shares based on transaction type
		switch transCode {
		case "Buy", "BTO": // Buy or Buy to Open
			holdings[symbol].Shares += qty
		case "Sell", "STC": // Sell or Sell to Close
			holdings[symbol].Shares -= qty
		case "CDIV": // Cash dividend (no share change)
			// Skip
		case "OEXP": // Option expiration
			// Skip
		case "ACH": // Transfer
			// Skip
		case "DTAX": // Tax withholding
			// Skip
		}

		_ = i
	}

	// Filter to holdings with positive shares
	fmt.Println("\n=== Current Holdings ===")
	var validHoldings []Holding
	for _, h := range holdings {
		if h.Shares > 0.0001 {
			validHoldings = append(validHoldings, *h)
			fmt.Printf("  %s: %.6f shares\n", h.Symbol, h.Shares)
		}
	}

	// Connect to database and update holdings
	db, err := sql.Open("sqlite", "data/finance.db")
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		return
	}
	defer db.Close()

	// Get Robinhood account ID
	var robinhoodID int64
	db.QueryRow("SELECT id FROM accounts WHERE name = 'Robinhood'").Scan(&robinhoodID)
	fmt.Printf("\nRobinhood Account ID: %d\n", robinhoodID)

	// Clear existing Robinhood holdings
	db.Exec("DELETE FROM holdings WHERE account_id = ?", robinhoodID)

	// Insert holdings (we'll need to look up current prices separately)
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Println("\nInserting holdings into database...")

	// Approximate prices for common symbols (you'd normally fetch these from an API)
	prices := map[string]float64{
		"VOO":   635.00,
		"VXUS":  78.00,
		"VHT":   330.00,
		"NVDA":  130.00,
		"META":  710.00,
		"MSFT":  380.00,
		"BLK":   1088.00,
		"JPM":   332.00,
		"TSM":   456.00,
		"MU":    915.00,
		"RTX":   193.00,
		"ETN":   355.00,
		"GOOGL": 338.00,
		"DDOG":  231.00,
		"IDNA":  39.00,
		"GLD":   376.00,
		"CEG":   265.00,
		"ANET":  133.00,
	}

	var totalValue float64
	for _, h := range validHoldings {
		price := prices[h.Symbol]
		if price == 0 {
			price = 100.00 // Default estimate
		}
		value := h.Shares * price

		assetClass := guessAssetClass(h.Symbol)

		_, err := db.Exec(`
			INSERT INTO holdings (account_id, symbol, name, shares, current_price, current_value, asset_class, last_updated)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, robinhoodID, h.Symbol, h.Name, h.Shares, price, value, assetClass, now)

		if err != nil {
			fmt.Printf("  Error inserting %s: %v\n", h.Symbol, err)
		} else {
			fmt.Printf("  %s: %.4f shares @ $%.2f = $%.2f\n", h.Symbol, h.Shares, price, value)
			totalValue += value
		}
	}

	fmt.Printf("\n=== Total Robinhood Value: $%.2f ===\n", totalValue)

	// Update Robinhood account balance
	db.Exec("UPDATE accounts SET balance = ? WHERE id = ?", totalValue, robinhoodID)
	fmt.Printf("Updated Robinhood account balance to $%.2f\n", totalValue)
}

func parseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "(", "-")
	s = strings.ReplaceAll(s, ")", "")

	val, _ := strconv.ParseFloat(s, 64)
	return val
}

func guessAssetClass(symbol string) string {
	symbol = strings.ToUpper(symbol)

	switch symbol {
	case "VOO", "SPY", "NVDA", "META", "MSFT", "JPM", "MU", "GOOGL", "DDOG", "ETN", "RTX", "CEG", "ANET", "BLK":
		return "us_stocks"
	case "VXUS", "TSM":
		return "international"
	case "VHT", "IDNA":
		return "us_stocks" // Healthcare is still US stocks
	case "GLD":
		return "other" // Gold
	default:
		return "us_stocks"
	}
}
