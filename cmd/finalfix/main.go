package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	// Get category IDs
	catIDs := make(map[string]int64)
	rows, _ := db.Query("SELECT id, name FROM categories")
	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		catIDs[name] = id
	}
	rows.Close()

	updates := []struct {
		pattern  string
		category string
	}{
		// Bills - T-Mobile variations
		{"T-Mobile Pcs Svc", "Bills"},
		// Transfer
		{"Venmo Payment", "Transfer"},
		{"Venmo Cashout", "Transfer"},
		{"STATEMENT CREDIT", "Transfer"},
		// Dining
		{"WHITE CASTLE", "Dining Out"},
		{"CATERING", "Dining Out"},
		{"RESTAURANT", "Dining Out"},
		// Shopping
		{"SWEETWATER", "Shopping"},
		{"STEELCASE", "Shopping"},
		{"TRADEHOME", "Shopping"},
		{"TRACTOR-SUPPLY", "Shopping"},
		{"TILLYS", "Shopping"},
		{"WINDSOR FASHION", "Shopping"},
		{"ZOLA.COM", "Shopping"},
		{"SP ", "Shopping"},
		{"BOOK FAIR", "Shopping"},
		{"CRUNCHLABS", "Shopping"},
		// Travel
		{"GETAWAYS", "Travel"},
		// Healthcare
		{"VISION FIRST", "Healthcare"},
		// Entertainment
		{"WACKY WILLY", "Entertainment"},
	}

	totalUpdated := 0
	for _, u := range updates {
		catID := catIDs[u.category]
		if catID == 0 {
			continue
		}
		result, _ := db.Exec(`
			UPDATE transactions SET category_id = ?
			WHERE LOWER(description) LIKE '%' || LOWER(?) || '%' AND category_id IS NULL
		`, catID, u.pattern)
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			fmt.Printf("  %-25s -> %-15s: %d\n", u.pattern, u.category, rowsAffected)
			totalUpdated += int(rowsAffected)
		}
	}

	fmt.Printf("\nUpdated: %d transactions\n", totalUpdated)

	// Final count
	var uncat, total int
	db.QueryRow("SELECT COUNT(*) FROM transactions WHERE category_id IS NULL").Scan(&uncat)
	db.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&total)
	fmt.Printf("\n=== FINAL: %d / %d uncategorized (%.1f%%) ===\n", uncat, total, float64(uncat)/float64(total)*100)

	// Show category breakdown
	fmt.Println("\nCategory Breakdown:")
	catRows, _ := db.Query(`
		SELECT COALESCE(c.name, 'Uncategorized') as cat, c.type, COUNT(*) as cnt, SUM(amount) as total
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		GROUP BY c.name
		ORDER BY ABS(SUM(amount)) DESC
	`)
	for catRows.Next() {
		var cat string
		var typ sql.NullString
		var cnt int
		var total float64
		catRows.Scan(&cat, &typ, &cnt, &total)
		fmt.Printf("  %-20s %4d txns  $%12.2f\n", cat, cnt, total)
	}
	catRows.Close()
}
