package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	fmt.Println("=== Holdings Table ===")
	var count int
	db.QueryRow("SELECT COUNT(*) FROM holdings").Scan(&count)
	fmt.Printf("Total holdings: %d\n\n", count)

	if count > 0 {
		rows, _ := db.Query(`
			SELECT h.id, a.name as account, h.symbol, h.name, h.shares,
			       COALESCE(h.current_value, 0) as value, COALESCE(h.asset_class, 'unknown')
			FROM holdings h
			JOIN accounts a ON h.account_id = a.id
			ORDER BY h.current_value DESC
		`)
		for rows.Next() {
			var id int64
			var account, symbol, name, assetClass string
			var shares, value float64
			rows.Scan(&id, &account, &symbol, &name, &shares, &value, &assetClass)
			fmt.Printf("  [%s] %s: %.2f shares = $%.2f (%s)\n", account, symbol, shares, value, assetClass)
		}
		rows.Close()
	}

	fmt.Println("\n=== Target Allocation ===")
	var allocCount int
	db.QueryRow("SELECT COUNT(*) FROM target_allocation").Scan(&allocCount)
	fmt.Printf("Target allocations: %d\n", allocCount)

	if allocCount > 0 {
		rows, _ := db.Query("SELECT asset_class, target_percent FROM target_allocation ORDER BY target_percent DESC")
		for rows.Next() {
			var assetClass string
			var pct float64
			rows.Scan(&assetClass, &pct)
			fmt.Printf("  %s: %.1f%%\n", assetClass, pct)
		}
		rows.Close()
	}
}
