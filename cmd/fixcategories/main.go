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

	// 1. Create CC Payment category (type 'exclude' to skip in calculations)
	// First check if it exists
	var ccPaymentID int64
	err = db.QueryRow("SELECT id FROM categories WHERE name = 'CC Payment'").Scan(&ccPaymentID)
	if err == sql.ErrNoRows {
		result, err := db.Exec("INSERT INTO categories (name, type, monthly_budget, color) VALUES ('CC Payment', 'savings', 0, '#475569')")
		if err != nil {
			fmt.Printf("Error creating CC Payment category: %v\n", err)
			return
		}
		ccPaymentID, _ = result.LastInsertId()
		fmt.Printf("Created CC Payment category with ID %d\n", ccPaymentID)
	} else {
		fmt.Printf("CC Payment category already exists with ID %d\n", ccPaymentID)
	}

	// 2. Move "Payment Thank You" transactions to CC Payment
	result, err := db.Exec(`
		UPDATE transactions SET category_id = ?
		WHERE LOWER(description) LIKE '%payment thank you%'
	`, ccPaymentID)
	if err != nil {
		fmt.Printf("Error updating transactions: %v\n", err)
		return
	}
	rows, _ := result.RowsAffected()
	fmt.Printf("Moved %d 'Payment Thank You' transactions to CC Payment\n", rows)

	// 3. Also handle other CC payment patterns
	result2, _ := db.Exec(`
		UPDATE transactions SET category_id = ?
		WHERE LOWER(description) LIKE '%payment - thank%'
		   OR LOWER(description) LIKE '%autopay payment%'
	`, ccPaymentID)
	rows2, _ := result2.RowsAffected()
	fmt.Printf("Moved %d additional CC payment transactions\n", rows2)

	// 4. Create "Shared Expenses" category for Zelle payments to others
	var sharedID int64
	err = db.QueryRow("SELECT id FROM categories WHERE name = 'Shared Expenses'").Scan(&sharedID)
	if err == sql.ErrNoRows {
		result, err := db.Exec("INSERT INTO categories (name, type, monthly_budget, color) VALUES ('Shared Expenses', 'wants', 300, '#F472B6')")
		if err != nil {
			fmt.Printf("Error creating Shared Expenses category: %v\n", err)
		} else {
			sharedID, _ = result.LastInsertId()
			fmt.Printf("Created Shared Expenses category with ID %d\n", sharedID)
		}
	}

	// Move outgoing Zelle payments (negative amounts) to Shared Expenses
	if sharedID > 0 {
		result3, _ := db.Exec(`
			UPDATE transactions SET category_id = ?
			WHERE LOWER(description) LIKE '%zelle payment to%'
			  AND amount < 0
		`, sharedID)
		rows3, _ := result3.RowsAffected()
		fmt.Printf("Moved %d outgoing Zelle payments to Shared Expenses\n", rows3)
	}

	// 5. Show updated category breakdown
	fmt.Println("\n=== Updated Category Totals (December) ===")
	catRows, _ := db.Query(`
		SELECT c.name, c.type, COUNT(*) as cnt, SUM(ABS(t.amount)) as total
		FROM transactions t
		JOIN categories c ON t.category_id = c.id
		WHERE strftime('%Y-%m', t.date) = '2026-12'
		GROUP BY c.name
		ORDER BY total DESC
	`)

	var needsTotal, wantsTotal, savingsTotal, excludeTotal float64
	for catRows.Next() {
		var name, typ string
		var cnt int
		var total float64
		catRows.Scan(&name, &typ, &cnt, &total)

		switch typ {
		case "needs":
			needsTotal += total
		case "wants":
			wantsTotal += total
		case "savings":
			if name == "CC Payment" {
				excludeTotal += total
			} else {
				savingsTotal += total
			}
		}

		fmt.Printf("  %-20s %-10s %3d txns  $%10.2f\n", name, "("+typ+")", cnt, total)
	}
	catRows.Close()

	fmt.Println("\n=== Corrected Monthly Summary ===")
	fmt.Printf("  Needs:              $%10.2f\n", needsTotal)
	fmt.Printf("  Wants:              $%10.2f\n", wantsTotal)
	fmt.Printf("  Savings/Invest:     $%10.2f\n", savingsTotal)
	fmt.Printf("  CC Payments (excl): $%10.2f\n", excludeTotal)
	fmt.Printf("  ─────────────────────────────\n")
	actualSpending := needsTotal + wantsTotal
	fmt.Printf("  Actual Spending:    $%10.2f\n", actualSpending)

	income := 6390.0
	saved := income - actualSpending
	rate := (saved / income) * 100
	fmt.Printf("  Income:             $%10.2f\n", income)
	fmt.Printf("  Saved:              $%10.2f\n", saved)
	fmt.Printf("  Savings Rate:       %10.1f%%\n", rate)
}
