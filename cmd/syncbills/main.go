package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "data/finance.db")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer db.Close()

	fmt.Println("Syncing Bills.xlsx data to finance database...")
	fmt.Println()

	// Update account balances from Bills.xlsx
	accounts := []struct {
		name    string
		balance float64
	}{
		{"Chase Checking", 156.59},
		{"Voya 401k", 113428.33},
		{"Robinhood", 12589.18},
		{"Betterment Roth IRA", 9270.47},
		{"SoFi Savings", 16785.44},
		{"Betterment HSA", 3695.16},
	}

	fmt.Println("Updating account balances:")
	for _, a := range accounts {
		result, err := db.Exec("UPDATE accounts SET balance = ? WHERE name = ?", a.balance, a.name)
		if err != nil {
			fmt.Printf("  Error updating %s: %v\n", a.name, err)
			continue
		}
		rows, _ := result.RowsAffected()
		if rows > 0 {
			fmt.Printf("  %s: $%.2f\n", a.name, a.balance)
		} else {
			fmt.Printf("  %s: not found in DB\n", a.name)
		}
	}

	// Update monthly income config
	fmt.Println("\nUpdating config:")
	db.Exec(`INSERT INTO config (key, value) VALUES ('monthly_income', '6390')
		ON CONFLICT(key) DO UPDATE SET value = '6390'`)
	fmt.Println("  Monthly income: $6,390")

	// Update category budgets based on Bills.xlsx breakdown
	// Needs: 42% = $2,701.75, Wants: 33% = $2,112.50, Savings: 23% = $1,476
	budgets := []struct {
		name   string
		budget float64
	}{
		// Needs categories
		{"Bills", 1322},          // Car + Insurance + House dues + Phone + Waste
		{"Groceries", 600},       // Estimated
		{"Transportation", 200},  // Gas
		{"Healthcare", 100},      // Misc medical

		// Wants categories
		{"Dining Out", 300},
		{"Entertainment", 200},
		{"Shopping", 500},
		{"Subscriptions", 100},   // Peacock + Spotify + Prime + Claude + Paramount + NFL

		// Savings categories
		{"Investments", 738},     // Per Bills: Savings 23% = $1,476 total (738 per check x2)
	}

	fmt.Println("\nUpdating category budgets:")
	for _, b := range budgets {
		result, err := db.Exec("UPDATE categories SET monthly_budget = ? WHERE name = ?", b.budget, b.name)
		if err != nil {
			fmt.Printf("  Error updating %s: %v\n", b.name, err)
			continue
		}
		rows, _ := result.RowsAffected()
		if rows > 0 {
			fmt.Printf("  %s: $%.0f/month\n", b.name, b.budget)
		}
	}

	// Show final account totals
	fmt.Println("\n=== Updated Account Balances ===")
	rows, _ := db.Query(`
		SELECT name, type, balance FROM accounts ORDER BY balance DESC
	`)
	var totalAssets float64
	for rows.Next() {
		var name, typ string
		var balance float64
		rows.Scan(&name, &typ, &balance)
		fmt.Printf("  %-25s %-12s $%12.2f\n", name, typ, balance)
		if typ != "credit" {
			totalAssets += balance
		}
	}
	rows.Close()

	fmt.Printf("\n  Total Assets: $%.2f\n", totalAssets)
	fmt.Printf("  Net Worth: $%.2f (after $18,115.75 mortgage)\n", totalAssets-18115.75)

	// Update goals with current progress
	fmt.Println("\n=== Updating Goals ===")

	// Calculate emergency fund (SoFi balance)
	db.Exec("UPDATE goals SET current_amount = 16785.44 WHERE name = 'Emergency Fund'")
	fmt.Println("  Emergency Fund: $16,785.44")

	// 401k progress for 2027 (current year contributions)
	// Using estimated YTD contribution
	db.Exec("UPDATE goals SET current_amount = 8000 WHERE name LIKE '%401k%'")
	fmt.Println("  401k 2027: $8,000 (YTD estimate)")

	// Roth IRA progress
	db.Exec("UPDATE goals SET current_amount = 2900 WHERE name LIKE '%Roth IRA%'")
	fmt.Println("  Roth IRA 2027: $2,900 (YTD estimate)")

	fmt.Println("\nSync complete!")
}
