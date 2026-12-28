package importer

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// RobinhoodHolding represents a single holding from Robinhood
type RobinhoodHolding struct {
	Symbol       string
	Name         string
	Quantity     float64
	Price        float64
	AverageCost  float64
	TotalValue   float64
	TotalReturn  float64
	PercentValue float64
}

// ParseRobinhoodCSV parses a Robinhood holdings CSV export
func ParseRobinhoodCSV(filepath string) ([]RobinhoodHolding, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	// Find column indices from header
	header := records[0]
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.ToLower(strings.TrimSpace(col))] = i
	}

	var holdings []RobinhoodHolding

	for i, row := range records[1:] {
		if len(row) == 0 {
			continue
		}

		h := RobinhoodHolding{}

		// Try different column name variations
		h.Symbol = getCol(row, colMap, "symbol", "ticker")
		h.Name = getCol(row, colMap, "name", "description", "instrument")
		h.Quantity = parseFloat(getCol(row, colMap, "quantity", "shares", "qty"))
		h.Price = parseFloat(getCol(row, colMap, "price", "last price", "current price", "last_price"))
		h.AverageCost = parseFloat(getCol(row, colMap, "average cost", "avg cost", "cost basis", "average_cost"))
		h.TotalValue = parseFloat(getCol(row, colMap, "equity", "total value", "market value", "value", "market_value"))
		h.TotalReturn = parseFloat(getCol(row, colMap, "total return", "gain/loss", "return", "total_return"))
		h.PercentValue = parseFloat(getCol(row, colMap, "percent", "percentage", "portfolio percent", "percent_equity"))

		// Skip empty rows
		if h.Symbol == "" {
			continue
		}

		// Calculate total value if not provided
		if h.TotalValue == 0 && h.Quantity > 0 && h.Price > 0 {
			h.TotalValue = h.Quantity * h.Price
		}

		holdings = append(holdings, h)
		_ = i // Avoid unused variable warning
	}

	return holdings, nil
}

func getCol(row []string, colMap map[string]int, names ...string) string {
	for _, name := range names {
		if idx, ok := colMap[name]; ok && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
	}
	return ""
}

func parseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "%", "")
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, ")")

	// Handle negative values in parentheses
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "(") {
		s = strings.TrimPrefix(s, "-")
		val, _ := strconv.ParseFloat(s, 64)
		return -val
	}

	val, _ := strconv.ParseFloat(s, 64)
	return val
}

// GuessAssetClass tries to categorize based on symbol
func GuessAssetClass(symbol string) string {
	symbol = strings.ToUpper(symbol)

	// Common ETF patterns
	switch {
	case strings.HasSuffix(symbol, "X"):
		return "other" // Mutual funds
	case strings.Contains(symbol, "BND") || strings.Contains(symbol, "AGG"):
		return "bonds"
	case strings.Contains(symbol, "VT") || strings.Contains(symbol, "VEA") || strings.Contains(symbol, "VWO"):
		return "international"
	case strings.Contains(symbol, "BTC") || strings.Contains(symbol, "ETH") || strings.Contains(symbol, "CRYPTO"):
		return "crypto"
	case len(symbol) <= 5:
		return "us_stocks" // Most individual stocks
	default:
		return "other"
	}
}
