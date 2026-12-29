package alerts

import (
	"fmt"
	"time"

	"github.com/dr-lol/finance-report/internal/db"
)

// Alert thresholds
const (
	LargeTransactionThreshold = 500.00 // Alert for transactions >= $500
	LowBalanceThreshold       = 150.00 // Alert when checking <= $150
)

// Savings milestones to track
var SavingsMilestones = []int{1000, 2000, 5000, 10000, 15000, 20000, 25000, 30000, 50000, 100000}

// Goal milestones to track (percentages)
var GoalMilestones = []int{25, 50, 75, 100}

// CheckLargeTransactions checks for recent transactions >= $500 and sends alerts
// Only checks transactions since the last sync
func CheckLargeTransactions(sinceDate time.Time) (int, error) {
	rows, err := db.DB.Query(`
		SELECT t.id, t.description, ABS(t.amount), c.name, a.name
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.date >= ?
		  AND ABS(t.amount) >= ?
		  AND NOT EXISTS (
			SELECT 1 FROM transaction_alerts
			WHERE transaction_id = t.id AND alert_type = 'large_transaction'
		  )
	`, sinceDate.Format("2006-01-02"), LargeTransactionThreshold)
	if err != nil {
		return 0, fmt.Errorf("failed to query large transactions: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var txID int64
		var merchant string
		var amount float64
		var category, accountName string

		if err := rows.Scan(&txID, &merchant, &amount, &category, &accountName); err != nil {
			continue
		}

		if err := SendLargeTransactionAlert(merchant, amount, category, accountName); err != nil {
			fmt.Printf("Warning: failed to send large transaction alert: %v\n", err)
			continue
		}

		// Record that we sent this alert
		_, _ = db.DB.Exec(`
			INSERT INTO transaction_alerts (transaction_id, alert_type)
			VALUES (?, 'large_transaction')
			ON CONFLICT DO NOTHING
		`, txID)

		alertsSent++
	}

	return alertsSent, nil
}

// CheckLowBalance checks if any checking account balance is <= $150
func CheckLowBalance() (int, error) {
	rows, err := db.DB.Query(`
		SELECT accounts.id, accounts.name, accounts.balance
		FROM accounts
		WHERE accounts.type = 'checking'
		  AND accounts.balance <= ?
		  AND NOT EXISTS (
			SELECT 1 FROM balance_alerts
			WHERE balance_alerts.account_id = accounts.id
			  AND balance_alerts.alert_type = 'low_balance'
			  AND date(balance_alerts.alert_date) = date('now')
		  )
	`, LowBalanceThreshold)
	if err != nil {
		return 0, fmt.Errorf("failed to query account balances: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var accountID int64
		var accountName string
		var balance float64

		if err := rows.Scan(&accountID, &accountName, &balance); err != nil {
			continue
		}

		if err := SendLowBalanceAlert(accountName, balance); err != nil {
			fmt.Printf("Warning: failed to send low balance alert: %v\n", err)
			continue
		}

		// Record alert (one per day per account)
		_, _ = db.DB.Exec(`
			INSERT INTO balance_alerts (account_id, alert_type, balance)
			VALUES (?, 'low_balance', ?)
		`, accountID, balance)

		alertsSent++
	}

	return alertsSent, nil
}

// CheckBillPayments checks for recent bill payments (recurring transactions)
func CheckBillPayments(sinceDate time.Time) (int, error) {
	// Look for transactions that match recurring bill patterns
	// Categories: Utilities, Rent, Insurance, Subscriptions, Debt payments
	rows, err := db.DB.Query(`
		SELECT t.id, t.description, ABS(t.amount), c.name, a.name, a.balance
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.date >= ?
		  AND c.name IN ('Utilities', 'Rent', 'Insurance', 'Subscriptions', 'Car Payment', 'Debt', 'CC Payment')
		  AND t.amount < 0
		  AND NOT EXISTS (
			SELECT 1 FROM transaction_alerts
			WHERE transaction_id = t.id AND alert_type = 'bill_paid'
		  )
	`, sinceDate.Format("2006-01-02"))
	if err != nil {
		return 0, fmt.Errorf("failed to query bill payments: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var txID int64
		var billName string
		var amount float64
		var category, accountName string
		var newBalance float64

		if err := rows.Scan(&txID, &billName, &amount, &category, &accountName, &newBalance); err != nil {
			continue
		}

		if err := SendBillPaidAlert(billName, amount, accountName, newBalance); err != nil {
			fmt.Printf("Warning: failed to send bill paid alert: %v\n", err)
			continue
		}

		_, _ = db.DB.Exec(`
			INSERT INTO transaction_alerts (transaction_id, alert_type)
			VALUES (?, 'bill_paid')
			ON CONFLICT DO NOTHING
		`, txID)

		alertsSent++
	}

	return alertsSent, nil
}

// CheckSavingsTransfers checks for recent transfers to savings accounts
func CheckSavingsTransfers(sinceDate time.Time) (int, error) {
	// Look for transfers to savings accounts (category: Transfer, positive amount on savings)
	rows, err := db.DB.Query(`
		SELECT t.id, t.amount, a.name, a.balance
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE t.date >= ?
		  AND a.type = 'savings'
		  AND t.amount > 0
		  AND c.name IN ('Transfer', 'Savings')
		  AND NOT EXISTS (
			SELECT 1 FROM transaction_alerts
			WHERE transaction_id = t.id AND alert_type = 'savings_transfer'
		  )
	`, sinceDate.Format("2006-01-02"))
	if err != nil {
		return 0, fmt.Errorf("failed to query savings transfers: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var txID int64
		var amount float64
		var accountName string
		var newBalance float64

		if err := rows.Scan(&txID, &amount, &accountName, &newBalance); err != nil {
			continue
		}

		if err := SendSavingsTransferAlert(amount, "Checking", accountName, newBalance); err != nil {
			fmt.Printf("Warning: failed to send savings transfer alert: %v\n", err)
			continue
		}

		_, _ = db.DB.Exec(`
			INSERT INTO transaction_alerts (transaction_id, alert_type)
			VALUES (?, 'savings_transfer')
			ON CONFLICT DO NOTHING
		`, txID)

		alertsSent++
	}

	return alertsSent, nil
}

// CheckGoalMilestones checks if any goals have crossed milestone thresholds
func CheckGoalMilestones() (int, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, current_amount, target_amount
		FROM goals
		WHERE target_amount > 0
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to query goals: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var goalID int64
		var goalName string
		var current, target float64

		if err := rows.Scan(&goalID, &goalName, &current, &target); err != nil {
			continue
		}

		percentComplete := int((current / target) * 100)

		// Check each milestone
		for _, milestone := range GoalMilestones {
			if percentComplete >= milestone {
				// Check if we've already sent this milestone alert
				var count int
				err := db.DB.QueryRow(`
					SELECT COUNT(*) FROM goal_alerts
					WHERE goal_id = ? AND milestone = ?
				`, goalID, milestone).Scan(&count)

				if err != nil || count > 0 {
					continue
				}

				if err := SendGoalMilestoneAlert(goalName, milestone, current, target); err != nil {
					fmt.Printf("Warning: failed to send goal milestone alert: %v\n", err)
					continue
				}

				_, _ = db.DB.Exec(`
					INSERT INTO goal_alerts (goal_id, milestone)
					VALUES (?, ?)
				`, goalID, milestone)

				alertsSent++
			}
		}
	}

	return alertsSent, nil
}

// CheckSavingsMilestones checks if savings accounts have crossed milestone amounts
func CheckSavingsMilestones() (int, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, balance
		FROM accounts
		WHERE type = 'savings'
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to query savings accounts: %w", err)
	}
	defer rows.Close()

	alertsSent := 0
	for rows.Next() {
		var accountID int64
		var accountName string
		var balance float64

		if err := rows.Scan(&accountID, &accountName, &balance); err != nil {
			continue
		}

		// Check each milestone
		for _, milestone := range SavingsMilestones {
			if balance >= float64(milestone) {
				// Check if we've already sent this milestone alert
				var count int
				err := db.DB.QueryRow(`
					SELECT COUNT(*) FROM savings_milestone_alerts
					WHERE account_id = ? AND milestone = ?
				`, accountID, milestone).Scan(&count)

				if err != nil || count > 0 {
					continue
				}

				if err := SendSavingsMilestoneAlert(accountName, milestone, balance); err != nil {
					fmt.Printf("Warning: failed to send savings milestone alert: %v\n", err)
					continue
				}

				_, _ = db.DB.Exec(`
					INSERT INTO savings_milestone_alerts (account_id, milestone)
					VALUES (?, ?)
				`, accountID, milestone)

				alertsSent++
			}
		}
	}

	return alertsSent, nil
}

// CheckAllTransactionAlerts runs all transaction-related alert checks
// Call this after Plaid sync
func CheckAllTransactionAlerts(sinceDate time.Time) (int, error) {
	totalAlerts := 0
	verbose := false // Set to true for debugging

	// Large transactions (alerts channel)
	n, err := CheckLargeTransactions(sinceDate)
	if err != nil {
		fmt.Printf("Warning: large transaction check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Large transactions: %d\n", n)
	}
	totalAlerts += n

	// Low balance (alerts channel)
	n, err = CheckLowBalance()
	if err != nil {
		fmt.Printf("Warning: low balance check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Low balance: %d\n", n)
	}
	totalAlerts += n

	// Bill payments (info channel)
	n, err = CheckBillPayments(sinceDate)
	if err != nil {
		fmt.Printf("Warning: bill payment check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Bill payments: %d\n", n)
	}
	totalAlerts += n

	// Savings transfers (info channel)
	n, err = CheckSavingsTransfers(sinceDate)
	if err != nil {
		fmt.Printf("Warning: savings transfer check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Savings transfers: %d\n", n)
	}
	totalAlerts += n

	// Goal milestones (info channel)
	n, err = CheckGoalMilestones()
	if err != nil {
		fmt.Printf("Warning: goal milestone check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Goal milestones: %d\n", n)
	}
	totalAlerts += n

	// Savings milestones (info channel)
	n, err = CheckSavingsMilestones()
	if err != nil {
		fmt.Printf("Warning: savings milestone check failed: %v\n", err)
	}
	if verbose && n > 0 {
		fmt.Printf("  [debug] Savings milestones: %d\n", n)
	}
	totalAlerts += n

	return totalAlerts, nil
}
