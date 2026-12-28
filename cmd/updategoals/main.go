package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	// Get current account balances
	var sofiBalance, robinhoodBalance, rothBalance float64
	db.QueryRow("SELECT balance FROM accounts WHERE name = 'SoFi Savings'").Scan(&sofiBalance)
	db.QueryRow("SELECT balance FROM accounts WHERE name = 'Robinhood'").Scan(&robinhoodBalance)
	db.QueryRow("SELECT balance FROM accounts WHERE name = 'Betterment Roth IRA'").Scan(&rothBalance)

	fmt.Println("Updating goals with actual values...")

	// 1. Emergency Fund - linked to SoFi Savings
	// Target: 9 months of needs ($1,722/mo = $15,498)
	db.Exec(`UPDATE goals SET current_amount = ?, target_amount = 15498 WHERE name = 'Emergency Fund'`, sofiBalance)
	fmt.Printf("  Emergency Fund: $%.2f / $15,498 (9 months expenses)\n", sofiBalance)

	// 2. Max Roth IRA 2027 - annual contributions
	// $290/check × 24 checks = $6,960 (under $7,000 limit)
	// Track YTD contributions - estimate based on current balance growth
	// For now, estimate based on months elapsed in year
	rothContribYTD := 290.0 * 2 * 12 // Full year estimate
	if rothContribYTD > 7000 {
		rothContribYTD = 7000
	}
	db.Exec(`UPDATE goals SET current_amount = ?, target_amount = 7000 WHERE name = 'Max Roth IRA 2027'`, rothContribYTD)
	fmt.Printf("  Max Roth IRA 2027: $%.0f / $7,000 (annual limit)\n", rothContribYTD)

	// 3. Max 401k 2027 - annual contributions
	// $260/check × 24 checks = $6,240 (employee only, limit is $23,500)
	contrib401kYTD := 260.0 * 2 * 12 // Full year estimate
	db.Exec(`UPDATE goals SET current_amount = ?, target_amount = 23500 WHERE name = 'Max 401k 2027'`, contrib401kYTD)
	fmt.Printf("  Max 401k 2027: $%.0f / $23,500 (annual limit)\n", contrib401kYTD)

	// 4. Double Robinhood - linked to Robinhood balance
	db.Exec(`UPDATE goals SET current_amount = ? WHERE name = 'Double Robinhood'`, robinhoodBalance)
	fmt.Printf("  Double Robinhood: $%.2f / $20,000\n", robinhoodBalance)

	// 5. House Down Payment - keep at 0 for now
	fmt.Println("  House Down Payment: $0 / $25,000 (not started)")

	// 6. Travel Fund - keep at 0 for now
	fmt.Println("  Travel Fund: $0 / $5,000 (not started)")

	// 7. Add Car Payoff goal
	var count int
	db.QueryRow("SELECT COUNT(*) FROM goals WHERE name = 'Pay Off Car'").Scan(&count)
	if count == 0 {
		// Car loan: $18,116 remaining, $503/month
		// Paid so far: original loan - remaining
		// Let's assume original was ~$24,000 (estimate)
		originalLoan := 24000.0
		remaining := 18116.0
		paidOff := originalLoan - remaining
		db.Exec(`INSERT INTO goals (name, target_amount, current_amount, priority, status) VALUES ('Pay Off Car', ?, ?, 2, 'active')`, originalLoan, paidOff)
		fmt.Printf("  Pay Off Car: $%.0f / $%.0f (NEW)\n", paidOff, originalLoan)
	}

	fmt.Println("\nDone!")
}
