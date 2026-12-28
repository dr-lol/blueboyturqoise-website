package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	fmt.Println("Walmart Transactions Summary:")
	fmt.Println("---------------------------------------------")

	var count int
	var total float64
	db.QueryRow(`
		SELECT COUNT(*), SUM(ABS(amount))
		FROM transactions
		WHERE LOWER(description) LIKE '%walmart%'
		   OR LOWER(description) LIKE '%wm supercenter%'
		   OR LOWER(description) LIKE '%wal-mart%'
		   OR LOWER(description) LIKE '%wm.com%'
	`).Scan(&count, &total)

	fmt.Printf("Total: %d transactions, $%.2f\n\n", count, total)

	fmt.Println("Sample transactions (largest first):")
	rows, _ := db.Query(`
		SELECT date, description, amount
		FROM transactions
		WHERE LOWER(description) LIKE '%walmart%'
		   OR LOWER(description) LIKE '%wm supercenter%'
		   OR LOWER(description) LIKE '%wal-mart%'
		   OR LOWER(description) LIKE '%wm.com%'
		ORDER BY ABS(amount) DESC
		LIMIT 15
	`)
	for rows.Next() {
		var date, desc string
		var amount float64
		rows.Scan(&date, &desc, &amount)
		if len(desc) > 40 {
			desc = desc[:40] + "..."
		}
		fmt.Printf("  %s  $%7.2f  %s\n", date[:10], amount, desc)
	}
	rows.Close()

	fmt.Println("\nBy amount range:")
	ranges := []struct {
		min, max float64
		label    string
	}{
		{0, 25, "Small ($0-25)"},
		{25, 75, "Medium ($25-75)"},
		{75, 150, "Large ($75-150)"},
		{150, 9999, "Very Large ($150+)"},
	}
	for _, r := range ranges {
		var cnt int
		var sum float64
		db.QueryRow(`
			SELECT COUNT(*), COALESCE(SUM(ABS(amount)),0)
			FROM transactions
			WHERE (LOWER(description) LIKE '%walmart%'
			   OR LOWER(description) LIKE '%wm supercenter%'
			   OR LOWER(description) LIKE '%wal-mart%')
			  AND ABS(amount) >= ? AND ABS(amount) < ?
		`, r.min, r.max).Scan(&cnt, &sum)
		fmt.Printf("  %-20s %3d txns  $%8.2f\n", r.label, cnt, sum)
	}
}
