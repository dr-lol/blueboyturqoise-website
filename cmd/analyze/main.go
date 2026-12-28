package main

import (
	"fmt"
	"os"

	"github.com/dr-lol/finance-report/internal/db"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	if err := db.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	rows, err := db.DB.Query(`
		SELECT
			c.name,
			c.type,
			c.monthly_budget,
			COALESCE(AVG(monthly_total), 0) as avg_spending,
			COALESCE(MIN(monthly_total), 0) as min_spending,
			COALESCE(MAX(monthly_total), 0) as max_spending,
			COUNT(DISTINCT month) as months
		FROM categories c
		LEFT JOIN (
			SELECT
				t.category_id,
				strftime('%Y-%m', t.date) as month,
				SUM(CASE
					WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
					WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
					ELSE 0
				END) as monthly_total
			FROM transactions t
			JOIN accounts a ON t.account_id = a.id
			WHERE t.date >= date('now', '-6 months')
			GROUP BY t.category_id, month
		) spending ON c.id = spending.category_id
		WHERE c.name NOT IN ('CC Payment', 'Transfer', 'Income', 'Shared Expenses', 'Emergency Fund', 'Retirement', 'Goals')
		GROUP BY c.id
		ORDER BY c.type DESC, avg_spending DESC
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Query error: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	fmt.Println("\n📊 6-Month Spending Analysis")
	fmt.Println("════════════════════════════════════════════════════════════════════════════")
	fmt.Printf("%-18s %-8s %10s %10s %10s %10s %6s\n", "Category", "Type", "Budget", "Avg/Mo", "Min", "Max", "Months")
	fmt.Println("────────────────────────────────────────────────────────────────────────────")

	var lastType string
	for rows.Next() {
		var name, ctype string
		var budget, avg, min, max float64
		var months int
		rows.Scan(&name, &ctype, &budget, &avg, &min, &max, &months)

		if ctype != lastType && lastType != "" {
			fmt.Println("────────────────────────────────────────────────────────────────────────────")
		}
		lastType = ctype

		status := "✓"
		if avg > budget && budget > 0 {
			status := "⚠️"
			_ = status
		} else if avg > budget*0.8 && budget > 0 {
			status := "⚡"
			_ = status
		}

		diff := budget - avg
		diffStr := ""
		if budget > 0 {
			if diff >= 0 {
				diffStr = fmt.Sprintf("+$%.0f", diff)
			} else {
				diffStr = fmt.Sprintf("-$%.0f", -diff)
				status = "⚠️"
			}
		}

		fmt.Printf("%-18s %-8s %9.0f %10.0f %10.0f %10.0f %6d %s %s\n",
			name, ctype, budget, avg, min, max, months, status, diffStr)
	}
	fmt.Println("════════════════════════════════════════════════════════════════════════════")
	fmt.Println("⚠️ = Over budget  ✓ = On track")
	fmt.Println()
}
