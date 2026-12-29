package db

import (
	"database/sql"
	"fmt"
	"time"
)

// GetAccounts returns all accounts
func GetAccounts() ([]Account, error) {
	rows, err := DB.Query(`
		SELECT id, name, type, institution, balance, plaid_enabled, plaid_id, last_synced, created_at, updated_at
		FROM accounts
		ORDER BY type, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		var lastSynced sql.NullTime
		var plaidID sql.NullString
		err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Institution, &a.Balance,
			&a.PlaidEnabled, &plaidID, &lastSynced, &a.CreatedAt, &a.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if plaidID.Valid {
			a.PlaidID = &plaidID.String
		}
		if lastSynced.Valid {
			a.LastSynced = &lastSynced.Time
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

// GetCategories returns all categories
func GetCategories() ([]Category, error) {
	rows, err := DB.Query(`
		SELECT id, name, type, monthly_budget, color, icon, created_at
		FROM categories
		ORDER BY type, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		var icon sql.NullString
		err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.MonthlyBudget, &c.Color, &icon, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		if icon.Valid {
			c.Icon = &icon.String
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// GetGoals returns all goals
func GetGoals() ([]Goal, error) {
	rows, err := DB.Query(`
		SELECT id, name, target_amount, current_amount, target_date, priority, recurring, account_id, status, created_at, updated_at
		FROM goals
		ORDER BY priority, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []Goal
	for rows.Next() {
		var g Goal
		var targetDate sql.NullTime
		var recurring sql.NullString
		var accID sql.NullInt64
		err := rows.Scan(&g.ID, &g.Name, &g.TargetAmount, &g.CurrentAmount, &targetDate,
			&g.Priority, &recurring, &accID, &g.Status, &g.CreatedAt, &g.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if targetDate.Valid {
			g.TargetDate = &targetDate.Time
		}
		if recurring.Valid {
			g.Recurring = &recurring.String
		}
		if accID.Valid {
			g.AccountID = &accID.Int64
		}
		goals = append(goals, g)
	}
	return goals, nil
}

// GetGoalProgress returns progress for all goals
func GetGoalProgress() ([]GoalProgress, error) {
	goals, err := GetGoals()
	if err != nil {
		return nil, err
	}

	var progress []GoalProgress
	for _, g := range goals {
		pct := 0.0
		if g.TargetAmount > 0 {
			pct = (g.CurrentAmount / g.TargetAmount) * 100
		}
		progress = append(progress, GoalProgress{
			Name:            g.Name,
			TargetAmount:    g.TargetAmount,
			CurrentAmount:   g.CurrentAmount,
			PercentComplete: pct,
			Priority:        g.Priority,
			Status:          g.Status,
		})
	}
	return progress, nil
}

// GetBudgetSummary returns budget summary for a given month
func GetBudgetSummary(month string) ([]BudgetSummary, error) {
	// Get categories with budgets
	categories, err := GetCategories()
	if err != nil {
		return nil, err
	}

	// Get actual spending per category for the month
	// Credit card accounts: positive amounts are charges (spending)
	// Checking/savings accounts: negative amounts are debits (spending)
	// Exclude transfer categories from totals
	rows, err := DB.Query(`
		SELECT c.id, COALESCE(SUM(
			CASE
				WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
				WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
				ELSE 0
			END
		), 0) as total
		FROM categories c
		LEFT JOIN transactions t ON t.category_id = c.id
			AND strftime('%Y-%m', t.date) = ?
		LEFT JOIN accounts a ON t.account_id = a.id
		WHERE c.name NOT IN ('CC Payment', 'Transfer', 'Income', 'Shared Expenses')
		   OR c.id IS NULL
		GROUP BY c.id
	`, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spending := make(map[int64]float64)
	for rows.Next() {
		var id int64
		var total float64
		if err := rows.Scan(&id, &total); err != nil {
			return nil, err
		}
		spending[id] = total
	}

	var summaries []BudgetSummary
	for _, cat := range categories {
		// Skip non-budget categories
		if cat.Name == "CC Payment" || cat.Name == "Transfer" || cat.Name == "Income" || cat.Name == "Shared Expenses" {
			continue
		}

		actual := spending[cat.ID]
		remaining := cat.MonthlyBudget - actual
		pctUsed := 0.0
		if cat.MonthlyBudget > 0 {
			pctUsed = (actual / cat.MonthlyBudget) * 100
		}

		summaries = append(summaries, BudgetSummary{
			Category:    cat.Name,
			Type:        cat.Type,
			Planned:     cat.MonthlyBudget,
			Actual:      actual,
			Remaining:   remaining,
			PercentUsed: pctUsed,
			Color:       cat.Color,
		})
	}

	return summaries, nil
}

// GetConfig returns a config value
func GetConfig(key string) (string, error) {
	var value string
	err := DB.QueryRow("SELECT value FROM config WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// SetConfig sets a config value
func SetConfig(key, value string) error {
	_, err := DB.Exec(`
		INSERT INTO config (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = ?, updated_at = CURRENT_TIMESTAMP
	`, key, value, value)
	return err
}

// GetTotalByType returns total spending by category type for a month
// Credit card accounts: positive amounts are charges (spending)
// Checking/savings accounts: negative amounts are debits (spending)
// Excludes CC Payment, Transfer, Income, Shared Expenses
func GetTotalByType(month string) (map[string]float64, error) {
	rows, err := DB.Query(`
		SELECT c.type, COALESCE(SUM(
			CASE
				WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
				WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
				ELSE 0
			END
		), 0) as total
		FROM categories c
		LEFT JOIN transactions t ON t.category_id = c.id
			AND strftime('%Y-%m', t.date) = ?
		LEFT JOIN accounts a ON t.account_id = a.id
		WHERE c.name NOT IN ('CC Payment', 'Transfer', 'Income', 'Shared Expenses')
		GROUP BY c.type
	`, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make(map[string]float64)
	for rows.Next() {
		var catType string
		var total float64
		if err := rows.Scan(&catType, &total); err != nil {
			return nil, err
		}
		totals[catType] = total
	}
	return totals, nil
}

// UpdateGoalProgress updates the current amount for a goal
func UpdateGoalProgress(goalID int64, amount float64) error {
	_, err := DB.Exec(`
		UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, amount, goalID)
	return err
}

// GetNetWorth calculates current net worth from account balances
func GetNetWorth() (float64, float64, float64, error) {
	var assets, liabilities float64

	// Assets (positive balance accounts)
	err := DB.QueryRow(`
		SELECT COALESCE(SUM(balance), 0) FROM accounts
		WHERE type IN ('checking', 'savings', 'brokerage', '401k', 'roth_ira', 'hsa')
	`).Scan(&assets)
	if err != nil {
		return 0, 0, 0, err
	}

	// Liabilities (credit card balances)
	err = DB.QueryRow(`
		SELECT COALESCE(SUM(ABS(balance)), 0) FROM accounts
		WHERE type = 'credit' AND balance < 0
	`).Scan(&liabilities)
	if err != nil {
		return 0, 0, 0, err
	}

	// Add car loan from config (if set)
	var carLoan float64
	DB.QueryRow(`SELECT CAST(value AS REAL) FROM config WHERE key = 'car_loan_balance'`).Scan(&carLoan)
	liabilities += carLoan

	return assets, liabilities, assets - liabilities, nil
}

// GetHoldings returns all investment holdings
func GetHoldings() ([]Holding, error) {
	rows, err := DB.Query(`
		SELECT id, account_id, symbol, name, shares, cost_basis, current_price, current_value, asset_class, last_updated
		FROM holdings
		ORDER BY account_id, symbol
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []Holding
	for rows.Next() {
		var h Holding
		var name, assetClass sql.NullString
		var costBasis, currentPrice, currentValue sql.NullFloat64
		err := rows.Scan(&h.ID, &h.AccountID, &h.Symbol, &name, &h.Shares,
			&costBasis, &currentPrice, &currentValue, &assetClass, &h.LastUpdated)
		if err != nil {
			return nil, err
		}
		if name.Valid {
			h.Name = &name.String
		}
		if assetClass.Valid {
			h.AssetClass = &assetClass.String
		}
		if costBasis.Valid {
			h.CostBasis = &costBasis.Float64
		}
		if currentPrice.Valid {
			h.CurrentPrice = &currentPrice.Float64
		}
		if currentValue.Valid {
			h.CurrentValue = &currentValue.Float64
		}
		holdings = append(holdings, h)
	}
	return holdings, nil
}

// GetTargetAllocation returns target asset allocation
func GetTargetAllocation() ([]TargetAllocation, error) {
	rows, err := DB.Query(`
		SELECT id, asset_class, target_percent
		FROM target_allocation
		ORDER BY target_percent DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allocations []TargetAllocation
	for rows.Next() {
		var a TargetAllocation
		err := rows.Scan(&a.ID, &a.AssetClass, &a.TargetPercent)
		if err != nil {
			return nil, err
		}
		allocations = append(allocations, a)
	}
	return allocations, nil
}

// GetAllocationSummary compares current holdings to target allocation
func GetAllocationSummary() ([]AllocationSummary, error) {
	targets, err := GetTargetAllocation()
	if err != nil {
		return nil, err
	}

	holdings, err := GetHoldings()
	if err != nil {
		return nil, err
	}

	// Calculate total portfolio value
	var totalValue float64
	for _, h := range holdings {
		if h.CurrentValue != nil {
			totalValue += *h.CurrentValue
		}
	}

	// Sum holdings by asset class
	byClass := make(map[string]float64)
	for _, h := range holdings {
		class := "other"
		if h.AssetClass != nil {
			class = *h.AssetClass
		}
		if h.CurrentValue != nil {
			byClass[class] += *h.CurrentValue
		}
	}

	var summaries []AllocationSummary
	for _, t := range targets {
		actual := byClass[t.AssetClass]
		actualPct := 0.0
		if totalValue > 0 {
			actualPct = (actual / totalValue) * 100
		}

		summaries = append(summaries, AllocationSummary{
			AssetClass:    t.AssetClass,
			TargetPercent: t.TargetPercent,
			ActualPercent: actualPct,
			ActualValue:   actual,
			Drift:         actualPct - t.TargetPercent,
		})
	}

	return summaries, nil
}

// CreateAlert creates a new alert
func CreateAlert(alertType, severity, message string) error {
	_, err := DB.Exec(`
		INSERT INTO alerts (type, severity, message)
		VALUES (?, ?, ?)
	`, alertType, severity, message)
	return err
}

// GetPendingAlerts returns unacknowledged alerts
func GetPendingAlerts() ([]Alert, error) {
	rows, err := DB.Query(`
		SELECT id, type, severity, message, data, acknowledged, discord_sent, created_at, acknowledged_at
		FROM alerts
		WHERE acknowledged = 0
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		var data sql.NullString
		var ackAt sql.NullTime
		err := rows.Scan(&a.ID, &a.Type, &a.Severity, &a.Message, &data,
			&a.Acknowledged, &a.DiscordSent, &a.CreatedAt, &ackAt)
		if err != nil {
			return nil, err
		}
		if data.Valid {
			a.Data = &data.String
		}
		if ackAt.Valid {
			a.AcknowledgedAt = &ackAt.Time
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

// AcknowledgeAlert marks an alert as acknowledged
func AcknowledgeAlert(id int64) error {
	_, err := DB.Exec(`
		UPDATE alerts SET acknowledged = 1, acknowledged_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, id)
	return err
}

// GetMonthlyIncome returns configured monthly income
func GetMonthlyIncome() (float64, error) {
	val, err := GetConfig("monthly_income")
	if err != nil {
		return 0, err
	}
	var income float64
	fmt.Sscanf(val, "%f", &income)
	return income, nil
}

// ReconcileGoals updates goal current_amount values from actual account data
// This keeps goals in sync with real-time balances and contributions
func ReconcileGoals() error {
	year := time.Now().Format("2006")

	// 1. Emergency Fund → SoFi Savings balance
	var sofiBalance float64
	DB.QueryRow("SELECT balance FROM accounts WHERE name = 'SoFi Savings'").Scan(&sofiBalance)
	if sofiBalance > 0 {
		DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
			WHERE name = 'Emergency Fund'`, sofiBalance)
	}

	// 2. Double Robinhood → Robinhood account balance
	var robinhoodBalance float64
	DB.QueryRow("SELECT balance FROM accounts WHERE name = 'Robinhood'").Scan(&robinhoodBalance)
	if robinhoodBalance > 0 {
		DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
			WHERE name = 'Double Robinhood'`, robinhoodBalance)
	}

	// 3. Roth IRA contributions → Calculate YTD from Betterment transactions
	// Get total Betterment contributions for the year
	var bettermentTotal float64
	DB.QueryRow(`
		SELECT COALESCE(SUM(ABS(amount)), 0)
		FROM transactions
		WHERE LOWER(description) LIKE '%betterment%'
		  AND amount < 0
		  AND strftime('%Y', date) = ?
	`, year).Scan(&bettermentTotal)

	// Split between Roth IRA and HSA based on account balance ratios
	var rothBalance, hsaBalance float64
	DB.QueryRow("SELECT balance FROM accounts WHERE type = 'roth_ira'").Scan(&rothBalance)
	DB.QueryRow("SELECT balance FROM accounts WHERE type = 'hsa'").Scan(&hsaBalance)

	totalBettermentAccounts := rothBalance + hsaBalance
	rothPct := 0.7 // Default 70% to Roth if no balance data
	if totalBettermentAccounts > 0 {
		rothPct = rothBalance / totalBettermentAccounts
	}

	rothContribYTD := bettermentTotal * rothPct
	if rothContribYTD > 7000 {
		rothContribYTD = 7000 // Cap at annual limit
	}

	// Update the current year's Roth IRA goal
	goalName := fmt.Sprintf("Max Roth IRA %s", year)
	DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
		WHERE name = ?`, rothContribYTD, goalName)

	// 4. HSA contributions
	hsaContribYTD := bettermentTotal * (1 - rothPct)
	if hsaContribYTD > 4150 {
		hsaContribYTD = 4150 // Cap at 2026 individual limit
	}
	hsaGoalName := fmt.Sprintf("Max HSA %s", year)
	DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
		WHERE name = ?`, hsaContribYTD, hsaGoalName)

	// 5. Pay Off Car → Update from car loan config (debt payoff goal)
	var carLoanBalance float64
	DB.QueryRow(`SELECT CAST(value AS REAL) FROM config WHERE key = 'car_loan_balance'`).Scan(&carLoanBalance)
	if carLoanBalance > 0 {
		// Car payoff is tracked as "amount paid so far" toward total loan
		// We need original loan amount to calculate current_amount
		var originalLoan float64
		DB.QueryRow("SELECT target_amount FROM goals WHERE name = 'Pay Off Car'").Scan(&originalLoan)
		if originalLoan > 0 {
			paidOff := originalLoan - carLoanBalance
			if paidOff < 0 {
				paidOff = 0
			}
			DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
				WHERE name = 'Pay Off Car'`, paidOff)
		}
	}

	// 6. 401k contributions → Keep config-based (pre-tax, not in bank transactions)
	// This requires payroll data we don't have, so we estimate based on config
	contrib401kPerCheck, _ := GetConfig("savings_401k_per_check")
	var perCheck float64
	fmt.Sscanf(contrib401kPerCheck, "%f", &perCheck)
	if perCheck == 0 {
		perCheck = 260 // Default
	}

	// Calculate elapsed paychecks this year (bi-weekly = 26/year)
	now := time.Now()
	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	weeksElapsed := now.Sub(yearStart).Hours() / (24 * 7)
	paychecksElapsed := int(weeksElapsed / 2)
	if paychecksElapsed > 26 {
		paychecksElapsed = 26
	}

	contrib401kYTD := perCheck * float64(paychecksElapsed)
	if contrib401kYTD > 23500 {
		contrib401kYTD = 23500 // Cap at 2027 limit
	}

	contrib401kGoalName := fmt.Sprintf("Max 401k %d", now.Year())
	DB.Exec(`UPDATE goals SET current_amount = ?, updated_at = CURRENT_TIMESTAMP
		WHERE name = ?`, contrib401kYTD, contrib401kGoalName)

	return nil
}

// GetSavingsRate calculates savings rate for a month
func GetSavingsRate(month string) (float64, error) {
	income, err := GetMonthlyIncome()
	if err != nil || income == 0 {
		return 0, err
	}

	totals, err := GetTotalByType(month)
	if err != nil {
		return 0, err
	}

	totalSpending := totals["needs"] + totals["wants"]
	saved := income - totalSpending
	return (saved / income) * 100, nil
}

// RecordNetWorthSnapshot saves current net worth to history
func RecordNetWorthSnapshot() error {
	assets, liabilities, netWorth, err := GetNetWorth()
	if err != nil {
		return err
	}

	today := time.Now().Format("2006-01-02")

	_, err = DB.Exec(`
		INSERT INTO net_worth_snapshots (date, total_assets, total_liabilities, net_worth)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(date) DO UPDATE SET
			total_assets = ?, total_liabilities = ?, net_worth = ?
	`, today, assets, liabilities, netWorth, assets, liabilities, netWorth)

	return err
}
