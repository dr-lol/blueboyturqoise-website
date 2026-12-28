package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "data/finance.db?_foreign_keys=on")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Read and execute migration
	content, err := os.ReadFile("migrations/003_add_rules.sql")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading migration: %v\n", err)
		os.Exit(1)
	}

	// Split by semicolon and execute each statement
	statements := strings.Split(string(content), ";")
	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		_, err := db.Exec(stmt)
		if err != nil {
			fmt.Printf("Statement %d failed: %v\n", i, err)
			fmt.Printf("SQL: %s\n", stmt[:min(100, len(stmt))])
		}
	}

	fmt.Println("Migration complete!")

	// Count rules
	var count int
	db.QueryRow("SELECT COUNT(*) FROM categorization_rules").Scan(&count)
	fmt.Printf("Total categorization rules: %d\n", count)

	// Now re-categorize all uncategorized transactions
	fmt.Println("\nRe-categorizing transactions...")

	rows, err := db.Query(`
		SELECT r.category_id, r.pattern, t.id
		FROM transactions t
		JOIN categorization_rules r ON LOWER(t.description) LIKE '%' || LOWER(r.pattern) || '%'
		WHERE t.category_id IS NULL
		ORDER BY r.priority DESC
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error querying: %v\n", err)
		os.Exit(1)
	}

	updates := make(map[int64]int64) // txID -> categoryID (first match wins due to priority ordering)
	for rows.Next() {
		var catID, txID int64
		var pattern string
		rows.Scan(&catID, &pattern, &txID)
		if _, exists := updates[txID]; !exists {
			updates[txID] = catID
		}
	}
	rows.Close()

	// Apply updates
	for txID, catID := range updates {
		db.Exec("UPDATE transactions SET category_id = ? WHERE id = ?", catID, txID)
	}

	fmt.Printf("Updated %d transactions\n", len(updates))

	// Final count
	var uncat int
	db.QueryRow("SELECT COUNT(*) FROM transactions WHERE category_id IS NULL").Scan(&uncat)
	var total int
	db.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&total)
	fmt.Printf("\nRemaining uncategorized: %d / %d (%.1f%%)\n", uncat, total, float64(uncat)/float64(total)*100)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
