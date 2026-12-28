package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	var groceriesID, shoppingID int64
	db.QueryRow("SELECT id FROM categories WHERE name = 'Groceries'").Scan(&groceriesID)
	db.QueryRow("SELECT id FROM categories WHERE name = 'Shopping'").Scan(&shoppingID)

	fmt.Printf("Groceries ID: %d, Shopping ID: %d\n\n", groceriesID, shoppingID)

	// Large Walmart orders ($150+) -> Groceries
	result1, _ := db.Exec(`
		UPDATE transactions SET category_id = ?
		WHERE (LOWER(description) LIKE '%walmart%'
		   OR LOWER(description) LIKE '%wm supercenter%'
		   OR LOWER(description) LIKE '%wal-mart%'
		   OR LOWER(description) LIKE '%wm.com%')
		  AND ABS(amount) >= 150
	`, groceriesID)
	large, _ := result1.RowsAffected()
	fmt.Printf("Large Walmart ($150+) -> Groceries: %d transactions\n", large)

	// Small Walmart orders (<$150) -> Shopping
	result2, _ := db.Exec(`
		UPDATE transactions SET category_id = ?
		WHERE (LOWER(description) LIKE '%walmart%'
		   OR LOWER(description) LIKE '%wm supercenter%'
		   OR LOWER(description) LIKE '%wal-mart%'
		   OR LOWER(description) LIKE '%wm.com%')
		  AND ABS(amount) < 150
	`, shoppingID)
	small, _ := result2.RowsAffected()
	fmt.Printf("Small Walmart (<$150) -> Shopping: %d transactions\n", small)

	// Show new totals
	fmt.Println("\nUpdated category totals:")
	var grocCount int
	var grocTotal float64
	db.QueryRow(`
		SELECT COUNT(*), SUM(ABS(amount)) FROM transactions WHERE category_id = ?
	`, groceriesID).Scan(&grocCount, &grocTotal)
	fmt.Printf("  Groceries: %d transactions, $%.2f\n", grocCount, grocTotal)

	var shopCount int
	var shopTotal float64
	db.QueryRow(`
		SELECT COUNT(*), SUM(ABS(amount)) FROM transactions WHERE category_id = ?
	`, shoppingID).Scan(&shopCount, &shopTotal)
	fmt.Printf("  Shopping:  %d transactions, $%.2f\n", shopCount, shopTotal)
}
