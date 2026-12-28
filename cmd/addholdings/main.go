package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "data/finance.db")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer db.Close()

	// Get account IDs
	var voyaID, rothID int64
	db.QueryRow("SELECT id FROM accounts WHERE name = 'Voya 401k'").Scan(&voyaID)
	db.QueryRow("SELECT id FROM accounts WHERE name = 'Betterment Roth IRA'").Scan(&rothID)

	fmt.Printf("Voya 401k ID: %d, Roth IRA ID: %d\n\n", voyaID, rothID)

	now := time.Now().Format("2006-01-02 15:04:05")

	// Clear existing holdings for these accounts
	db.Exec("DELETE FROM holdings WHERE account_id IN (?, ?)", voyaID, rothID)

	// 401k: SSGA Retirement 2055 Fund (100%)
	fmt.Println("Adding 401k holdings:")
	_, err = db.Exec(`
		INSERT INTO holdings (account_id, symbol, name, shares, current_value, asset_class, last_updated)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, voyaID, "SSFNX", "SSGA Retirement 2055 Fund", 1, 113428.33, "other", now)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else {
		fmt.Println("  SSFNX (SSGA Retirement 2055): $113,428.33")
	}

	// Roth IRA holdings from Betterment
	rothHoldings := []struct {
		symbol     string
		name       string
		value      float64
		assetClass string
	}{
		{"SPYM", "U.S. Large Cap Stocks", 4659.06, "us_stocks"},
		{"SPSM", "U.S. Small Cap Stocks", 387.96, "us_stocks"},
		{"SPMD", "U.S. Mid Cap Stocks", 386.13, "us_stocks"},
		{"VWO", "International Emerging Market Stocks", 753.96, "international"},
		{"VEA", "International Developed Market Stocks", 2418.15, "international"},
		{"JCPB", "U.S. High Quality Bonds", 324.88, "bonds"},
		{"AGG", "U.S. High Quality Bonds", 324.88, "bonds"},
		{"BNDX", "International Bonds", 143.34, "bonds"},
		{"VWOB", "International Emerging Market Bonds", 114.63, "bonds"},
		{"CASH", "Cash", 52.57, "cash"},
	}

	fmt.Println("\nAdding Roth IRA holdings:")
	var rothTotal float64
	for _, h := range rothHoldings {
		// Estimate shares (we don't have exact share counts, use value as placeholder)
		shares := 1.0 // Placeholder
		_, err = db.Exec(`
			INSERT INTO holdings (account_id, symbol, name, shares, current_value, asset_class, last_updated)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, rothID, h.symbol, h.name, shares, h.value, h.assetClass, now)
		if err != nil {
			fmt.Printf("  Error %s: %v\n", h.symbol, err)
		} else {
			fmt.Printf("  %s: $%.2f (%s)\n", h.symbol, h.value, h.assetClass)
			rothTotal += h.value
		}
	}
	fmt.Printf("\n  Roth Total: $%.2f\n", rothTotal)

	// Update target allocation based on actual holdings
	fmt.Println("\n=== Updating Target Allocation ===")
	db.Exec("DELETE FROM target_allocation")

	// Based on Roth allocation (Betterment's recommendation)
	allocations := []struct {
		assetClass string
		pct        float64
	}{
		{"us_stocks", 57.0},      // Large + Mid + Small cap
		{"international", 33.0}, // VEA + VWO
		{"bonds", 9.0},          // AGG + JCPB + BNDX + VWOB
		{"cash", 1.0},
	}

	for _, a := range allocations {
		db.Exec("INSERT INTO target_allocation (asset_class, target_percent) VALUES (?, ?)", a.assetClass, a.pct)
		fmt.Printf("  %s: %.0f%%\n", a.assetClass, a.pct)
	}

	// Final summary
	fmt.Println("\n=== Holdings Summary ===")
	rows, _ := db.Query(`
		SELECT a.name, COUNT(*) as holdings, SUM(h.current_value) as total
		FROM holdings h
		JOIN accounts a ON h.account_id = a.id
		GROUP BY a.id
	`)
	var grandTotal float64
	for rows.Next() {
		var name string
		var count int
		var total float64
		rows.Scan(&name, &count, &total)
		fmt.Printf("  %s: %d holdings, $%.2f\n", name, count, total)
		grandTotal += total
	}
	rows.Close()
	fmt.Printf("\n  Total Investment Holdings: $%.2f\n", grandTotal)
}
