package alerts

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/dr-lol/finance-report/internal/db"
)

// BiweeklyBudget defines the budget for a category over a 14-day pay period
type BiweeklyBudget struct {
	Category string
	Amount   float64
}

// DefaultBudgets defines the bi-weekly budget amounts for monitored categories
// These are derived from monthly budgets divided by 2
var DefaultBudgets = []BiweeklyBudget{
	{Category: "Groceries", Amount: 300.00},      // Monthly $600 / 2
	{Category: "Dining Out", Amount: 200.00},     // Monthly $400 / 2
	{Category: "Shopping", Amount: 200.00},       // Monthly $400 / 2
	{Category: "Entertainment", Amount: 75.00},   // Monthly $150 / 2
}

// Thresholds
const (
	WarningThreshold = 0.90 // 90% of budget
	BreachThreshold  = 1.00 // 100% of budget
)

// GetPayPeriodStart calculates the start of the current pay period
// based on PAY_PERIOD_START and PAY_PERIOD_DAYS environment variables
func GetPayPeriodStart() (time.Time, error) {
	startStr := os.Getenv("PAY_PERIOD_START")
	if startStr == "" {
		startStr = "2027-01-01" // Default reference date
	}

	daysStr := os.Getenv("PAY_PERIOD_DAYS")
	if daysStr == "" {
		daysStr = "14" // Default bi-weekly
	}

	refDate, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid PAY_PERIOD_START format: %w", err)
	}

	periodDays, err := strconv.Atoi(daysStr)
	if err != nil || periodDays <= 0 {
		return time.Time{}, fmt.Errorf("invalid PAY_PERIOD_DAYS: %w", err)
	}

	now := time.Now()

	// Calculate days since reference date
	daysSinceRef := int(now.Sub(refDate).Hours() / 24)

	// Handle dates before reference (negative daysSinceRef)
	if daysSinceRef < 0 {
		// Calculate how many periods before the reference
		periodsBack := (-daysSinceRef / periodDays) + 1
		daysSinceRef = daysSinceRef + (periodsBack * periodDays)
	}

	// Find current period start
	daysIntoPeriod := daysSinceRef % periodDays
	periodStart := now.AddDate(0, 0, -daysIntoPeriod)

	// Normalize to start of day
	periodStart = time.Date(periodStart.Year(), periodStart.Month(), periodStart.Day(), 0, 0, 0, 0, periodStart.Location())

	return periodStart, nil
}

// GetPayPeriodEnd returns the end of the current pay period
func GetPayPeriodEnd(start time.Time) time.Time {
	daysStr := os.Getenv("PAY_PERIOD_DAYS")
	if daysStr == "" {
		daysStr = "14"
	}
	periodDays, _ := strconv.Atoi(daysStr)
	if periodDays <= 0 {
		periodDays = 14
	}
	return start.AddDate(0, 0, periodDays)
}

// GetSpendingForPeriod queries the total spending for a category within the given date range
func GetSpendingForPeriod(category string, startDate, endDate time.Time) (float64, error) {
	// Credit card accounts: positive amounts are charges (spending)
	// Checking/savings accounts: negative amounts are debits (spending)
	var total float64
	err := db.DB.QueryRow(`
		SELECT COALESCE(SUM(
			CASE
				WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
				WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
				ELSE 0
			END
		), 0)
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE c.name = ?
		  AND t.date >= ?
		  AND t.date < ?
	`, category, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).Scan(&total)

	return total, err
}

// HasAlertBeenSent checks if an alert has already been sent for this category/threshold/period
func HasAlertBeenSent(category, thresholdType string, periodStart time.Time) (bool, error) {
	var count int
	// Use date() function to handle both "2026-12-17" and "2026-12-17T00:00:00Z" formats
	err := db.DB.QueryRow(`
		SELECT COUNT(*) FROM budget_alerts
		WHERE category = ? AND threshold_type = ? AND date(pay_period_start) = date(?)
	`, category, thresholdType, periodStart.Format("2006-01-02")).Scan(&count)

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// RecordAlertSent records that an alert has been sent
func RecordAlertSent(category, thresholdType string, periodStart time.Time) error {
	// Store as date-only string for consistent comparison
	_, err := db.DB.Exec(`
		INSERT INTO budget_alerts (category, threshold_type, pay_period_start)
		VALUES (?, ?, date(?))
		ON CONFLICT DO NOTHING
	`, category, thresholdType, periodStart.Format("2006-01-02"))
	return err
}

// CheckBudgetAlerts checks all budget categories and sends alerts as needed
// Returns the number of alerts sent and any error
func CheckBudgetAlerts() (int, error) {
	// Check if Discord webhook is configured (check both new and legacy env vars)
	webhookURL := os.Getenv("DISCORD_WEBHOOK_ALERTS")
	if webhookURL == "" {
		webhookURL = os.Getenv("DISCORD_WEBHOOK_URL")
	}
	if webhookURL == "" {
		return 0, nil // Silently skip if not configured
	}

	periodStart, err := GetPayPeriodStart()
	if err != nil {
		return 0, fmt.Errorf("failed to calculate pay period: %w", err)
	}
	periodEnd := GetPayPeriodEnd(periodStart)

	alertsSent := 0

	for _, budget := range DefaultBudgets {
		spent, err := GetSpendingForPeriod(budget.Category, periodStart, periodEnd)
		if err != nil {
			// Log but continue checking other categories
			fmt.Printf("Warning: failed to get spending for %s: %v\n", budget.Category, err)
			continue
		}

		if budget.Amount <= 0 {
			continue // Skip categories with no budget
		}

		percentUsed := (spent / budget.Amount) * 100

		// Check breach threshold first (100%)
		if spent >= budget.Amount*BreachThreshold {
			sent, err := HasAlertBeenSent(budget.Category, "breach", periodStart)
			if err != nil {
				fmt.Printf("Warning: failed to check alert status for %s: %v\n", budget.Category, err)
				continue
			}
			if !sent {
				if err := SendBudgetBreach(budget.Category, spent, budget.Amount, percentUsed); err != nil {
					fmt.Printf("Warning: failed to send breach alert for %s: %v\n", budget.Category, err)
					continue
				}
				if err := RecordAlertSent(budget.Category, "breach", periodStart); err != nil {
					fmt.Printf("Warning: failed to record breach alert for %s: %v\n", budget.Category, err)
				}
				alertsSent++

				// Also record warning as sent if we're at breach level
				// (prevents sending warning after breach)
				_ = RecordAlertSent(budget.Category, "warning", periodStart)
			}
			continue
		}

		// Check warning threshold (90%)
		if spent >= budget.Amount*WarningThreshold {
			sent, err := HasAlertBeenSent(budget.Category, "warning", periodStart)
			if err != nil {
				fmt.Printf("Warning: failed to check alert status for %s: %v\n", budget.Category, err)
				continue
			}
			if !sent {
				if err := SendBudgetWarning(budget.Category, spent, budget.Amount, percentUsed); err != nil {
					fmt.Printf("Warning: failed to send warning alert for %s: %v\n", budget.Category, err)
					continue
				}
				if err := RecordAlertSent(budget.Category, "warning", periodStart); err != nil {
					fmt.Printf("Warning: failed to record warning alert for %s: %v\n", budget.Category, err)
				}
				alertsSent++
			}
		}
	}

	return alertsSent, nil
}

// GetBudgetStatus returns the current spending status for all monitored categories
// Useful for CLI display
func GetBudgetStatus() ([]BudgetStatus, error) {
	periodStart, err := GetPayPeriodStart()
	if err != nil {
		return nil, err
	}
	periodEnd := GetPayPeriodEnd(periodStart)

	var statuses []BudgetStatus
	for _, budget := range DefaultBudgets {
		spent, err := GetSpendingForPeriod(budget.Category, periodStart, periodEnd)
		if err != nil {
			continue
		}

		percentUsed := 0.0
		if budget.Amount > 0 {
			percentUsed = (spent / budget.Amount) * 100
		}

		status := "ok"
		if percentUsed >= 100 {
			status = "breach"
		} else if percentUsed >= 90 {
			status = "warning"
		}

		// Check if alerts were sent
		warningSent, _ := HasAlertBeenSent(budget.Category, "warning", periodStart)
		breachSent, _ := HasAlertBeenSent(budget.Category, "breach", periodStart)

		statuses = append(statuses, BudgetStatus{
			Category:    budget.Category,
			Budget:      budget.Amount,
			Spent:       spent,
			Remaining:   budget.Amount - spent,
			PercentUsed: percentUsed,
			Status:      status,
			WarningSent: warningSent,
			BreachSent:  breachSent,
			PeriodStart: periodStart,
			PeriodEnd:   periodEnd,
		})
	}

	return statuses, nil
}

// BudgetStatus represents the current status of a budget category
type BudgetStatus struct {
	Category    string
	Budget      float64
	Spent       float64
	Remaining   float64
	PercentUsed float64
	Status      string // "ok", "warning", "breach"
	WarningSent bool
	BreachSent  bool
	PeriodStart time.Time
	PeriodEnd   time.Time
}

// GetCategoryIDByName returns the category ID for a given name
func GetCategoryIDByName(name string) (int64, error) {
	var id int64
	err := db.DB.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("category not found: %s", name)
	}
	return id, err
}
