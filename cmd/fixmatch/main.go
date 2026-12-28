package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db?_foreign_keys=on")
	defer db.Close()

	// Check categories table structure
	fmt.Println("Current categories:")
	rows, _ := db.Query("SELECT id, name, type FROM categories")
	for rows.Next() {
		var id int
		var name, typ string
		rows.Scan(&id, &name, &typ)
		fmt.Printf("  [%d] %s (%s)\n", id, name, typ)
	}
	rows.Close()

	// Add Income and Transfer categories (using 'savings' type to pass CHECK constraint)
	fmt.Println("\nAdding Income and Transfer categories...")

	// Check if Income exists
	var incomeCount int
	db.QueryRow("SELECT COUNT(*) FROM categories WHERE name = 'Income'").Scan(&incomeCount)
	if incomeCount == 0 {
		result, err := db.Exec("INSERT INTO categories (name, type) VALUES ('Income', 'savings')")
		if err != nil {
			fmt.Printf("Error inserting Income: %v\n", err)
		} else {
			id, _ := result.LastInsertId()
			fmt.Printf("Inserted Income with ID %d\n", id)
		}
	}

	var transferCount int
	db.QueryRow("SELECT COUNT(*) FROM categories WHERE name = 'Transfer'").Scan(&transferCount)
	if transferCount == 0 {
		result, err := db.Exec("INSERT INTO categories (name, type) VALUES ('Transfer', 'savings')")
		if err != nil {
			fmt.Printf("Error inserting Transfer: %v\n", err)
		} else {
			id, _ := result.LastInsertId()
			fmt.Printf("Inserted Transfer with ID %d\n", id)
		}
	}

	// Get category IDs
	var incomeID, transferID int64
	db.QueryRow("SELECT id FROM categories WHERE name = 'Income'").Scan(&incomeID)
	db.QueryRow("SELECT id FROM categories WHERE name = 'Transfer'").Scan(&transferID)
	fmt.Printf("Income ID: %d, Transfer ID: %d\n", incomeID, transferID)

	if incomeID == 0 || transferID == 0 {
		fmt.Println("Failed to create categories, exiting")
		return
	}

	// Direct updates
	fmt.Println("\nApplying category updates...")

	// Update directly with known IDs
	updates := []struct {
		pattern string
		catID   int64
	}{
		// Transfers
		{"Payment Thank You", transferID},
		{"Zelle Payment", transferID},
		{"Sofi Bank Transfer", transferID},
		{"Online Transfer", transferID},
		// Income
		{"Yum Connect", incomeID},
		{"Payroll", incomeID},
	}

	totalUpdated := 0
	for _, u := range updates {
		result, _ := db.Exec(`
			UPDATE transactions SET category_id = ?
			WHERE LOWER(description) LIKE '%' || LOWER(?) || '%' AND category_id IS NULL
		`, u.catID, u.pattern)
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			fmt.Printf("  %-25s -> cat %d: %d transactions\n", u.pattern, u.catID, rowsAffected)
			totalUpdated += int(rowsAffected)
		}
	}

	fmt.Printf("\nTotal updates: %d transactions\n", totalUpdated)

	// Final count
	var uncat, total int
	db.QueryRow("SELECT COUNT(*) FROM transactions WHERE category_id IS NULL").Scan(&uncat)
	db.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&total)
	fmt.Printf("\n=== FINAL: %d / %d uncategorized (%.1f%%) ===\n", uncat, total, float64(uncat)/float64(total)*100)

	// Show category breakdown
	fmt.Println("\nBy category:")
	catRows, _ := db.Query(`
		SELECT COALESCE(c.name, 'Uncategorized') as cat, COUNT(*) as cnt, SUM(amount) as total
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		GROUP BY c.name
		ORDER BY cnt DESC
	`)
	for catRows.Next() {
		var cat string
		var cnt int
		var total float64
		catRows.Scan(&cat, &cnt, &total)
		fmt.Printf("  %-20s %4d txns  $%10.2f\n", cat, cnt, total)
	}
	catRows.Close()
}
