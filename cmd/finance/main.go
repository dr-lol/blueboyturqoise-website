package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dr-lol/finance-report/internal/db"
	"github.com/dr-lol/finance-report/internal/importer"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

func init() {
	// Load .env file if it exists (ignore error if not found)
	godotenv.Load()
}

var rootCmd = &cobra.Command{
	Use:   "finance",
	Short: "Personal finance tracking and advisory agent",
	Long: `A local-first personal finance agent for tracking budgets,
investments, goals, and providing financial advisory features.

Commands:
  budget    View and manage budgets
  invest    View investment portfolio and allocation
  goals     View and track financial goals
  accounts  View account balances
  alerts    View and manage alerts
  scenario  Run financial scenarios`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if err := db.Init(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
			os.Exit(1)
		}
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		db.Close()
	},
}

var budgetCmd = &cobra.Command{
	Use:   "budget",
	Short: "View budget status",
	Long:  "View current month's budget vs actual spending by category",
	Run: func(cmd *cobra.Command, args []string) {
		month := time.Now().Format("2006-01")

		fmt.Printf("\n📊 Budget Summary for %s\n", month)
		fmt.Println(strings.Repeat("─", 60))

		summaries, err := db.GetBudgetSummary(month)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		// Group by type
		types := []string{"needs", "wants", "savings"}
		typeNames := map[string]string{
			"needs":   "🏠 NEEDS",
			"wants":   "🎮 WANTS",
			"savings": "💰 SAVINGS",
		}

		for _, t := range types {
			fmt.Printf("\n%s\n", typeNames[t])
			var typeTotal, typeBudget float64

			for _, s := range summaries {
				if s.Type != t || s.Planned == 0 {
					continue
				}

				typeTotal += s.Actual
				typeBudget += s.Planned

				// Progress bar
				barLen := 20
				filled := int((s.PercentUsed / 100) * float64(barLen))
				if filled > barLen {
					filled = barLen
				}
				bar := strings.Repeat("█", filled) + strings.Repeat("░", barLen-filled)

				// Status indicator
				status := "✓"
				if s.PercentUsed >= 100 {
					status = "⚠️"
				} else if s.PercentUsed >= 80 {
					status = "⚡"
				}

				fmt.Printf("  %-15s [%s] $%.0f / $%.0f (%5.1f%%) %s\n",
					s.Category, bar, s.Actual, s.Planned, s.PercentUsed, status)
			}

			if typeBudget > 0 {
				fmt.Printf("  %s\n", strings.Repeat("─", 55))
				fmt.Printf("  %-15s                        $%.0f / $%.0f\n",
					"SUBTOTAL", typeTotal, typeBudget)
			}
		}

		// Overall summary
		income, _ := db.GetMonthlyIncome()
		totals, _ := db.GetTotalByType(month)
		totalSpent := totals["needs"] + totals["wants"]
		saved := income - totalSpent
		savingsRate := 0.0
		if income > 0 {
			savingsRate = (saved / income) * 100
		}

		fmt.Printf("\n%s\n", strings.Repeat("─", 60))
		fmt.Printf("💵 Income:       $%.0f\n", income)
		fmt.Printf("💸 Total Spent:  $%.0f\n", totalSpent)
		fmt.Printf("💰 Saved:        $%.0f (%.1f%%)\n", saved, savingsRate)
		fmt.Println()
	},
}

var investCmd = &cobra.Command{
	Use:   "invest",
	Short: "View investment portfolio",
	Long:  "View current portfolio holdings and asset allocation",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("\n📈 Investment Portfolio")
		fmt.Println(strings.Repeat("─", 60))

		// Get allocation summary
		allocations, err := db.GetAllocationSummary()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(allocations) == 0 {
			fmt.Println("No holdings recorded yet.")
			fmt.Println("\nAdd holdings with: finance invest add <symbol> <shares> <value>")
			return
		}

		fmt.Println("\n🎯 Asset Allocation (Target vs Actual)")
		fmt.Printf("  %-15s %8s %8s %10s %8s\n", "Asset Class", "Target", "Actual", "Value", "Drift")
		fmt.Println("  " + strings.Repeat("─", 53))

		for _, a := range allocations {
			driftIcon := ""
			if a.Drift > 5 {
				driftIcon = "⬆️"
			} else if a.Drift < -5 {
				driftIcon = "⬇️"
			}
			fmt.Printf("  %-15s %7.1f%% %7.1f%% %10s %+6.1f%% %s\n",
				formatAssetClass(a.AssetClass),
				a.TargetPercent,
				a.ActualPercent,
				formatMoney(a.ActualValue),
				a.Drift,
				driftIcon)
		}

		// Get holdings
		holdings, err := db.GetHoldings()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting holdings: %v\n", err)
			return
		}

		if len(holdings) > 0 {
			fmt.Println("\n📋 Holdings")
			fmt.Printf("  %-8s %10s %12s %12s\n", "Symbol", "Shares", "Price", "Value")
			fmt.Println("  " + strings.Repeat("─", 46))

			var total float64
			for _, h := range holdings {
				price := 0.0
				value := 0.0
				if h.CurrentPrice != nil {
					price = *h.CurrentPrice
				}
				if h.CurrentValue != nil {
					value = *h.CurrentValue
					total += value
				}
				fmt.Printf("  %-8s %10.2f %12s %12s\n",
					h.Symbol, h.Shares, formatMoney(price), formatMoney(value))
			}
			fmt.Println("  " + strings.Repeat("─", 46))
			fmt.Printf("  %-8s %10s %12s %12s\n", "TOTAL", "", "", formatMoney(total))
		}

		fmt.Println()
	},
}

var goalsCmd = &cobra.Command{
	Use:   "goals",
	Short: "View financial goals",
	Long:  "View progress toward financial goals",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("\n🎯 Financial Goals")
		fmt.Println(strings.Repeat("─", 60))

		progress, err := db.GetGoalProgress()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		for _, g := range progress {
			// Progress bar
			barLen := 25
			filled := int((g.PercentComplete / 100) * float64(barLen))
			if filled > barLen {
				filled = barLen
			}
			bar := strings.Repeat("█", filled) + strings.Repeat("░", barLen-filled)

			// Status icon
			icon := "⏳"
			if g.PercentComplete >= 100 {
				icon = "✅"
			} else if g.PercentComplete >= 75 {
				icon = "🔥"
			} else if g.PercentComplete >= 50 {
				icon = "📈"
			}

			fmt.Printf("\n%s %s (Priority %d)\n", icon, g.Name, g.Priority)
			fmt.Printf("   [%s] %.1f%%\n", bar, g.PercentComplete)
			fmt.Printf("   $%.0f / $%.0f ($%.0f remaining)\n",
				g.CurrentAmount, g.TargetAmount, g.TargetAmount-g.CurrentAmount)
		}

		fmt.Println()
	},
}

var accountsCmd = &cobra.Command{
	Use:   "accounts",
	Short: "View account balances",
	Long:  "View all account balances and net worth",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("\n🏦 Account Balances")
		fmt.Println(strings.Repeat("─", 60))

		accounts, err := db.GetAccounts()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		typeNames := map[string]string{
			"checking":  "💳 Checking",
			"savings":   "🐷 Savings",
			"credit":    "💳 Credit Card",
			"brokerage": "📈 Brokerage",
			"401k":      "🏢 401k",
			"roth_ira":  "🌟 Roth IRA",
			"hsa":       "🏥 HSA",
		}

		var totalAssets, totalLiabilities float64
		for _, a := range accounts {
			typeName := typeNames[a.Type]
			if typeName == "" {
				typeName = a.Type
			}

			balanceStr := formatMoney(a.Balance)
			if a.Type == "credit" && a.Balance < 0 {
				totalLiabilities += -a.Balance
				balanceStr = fmt.Sprintf("-$%.2f", -a.Balance)
			} else {
				totalAssets += a.Balance
			}

			fmt.Printf("  %-20s %-15s %15s\n", a.Name, typeName, balanceStr)
		}

		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("  %-20s %-15s %15s\n", "Total Assets", "", formatMoney(totalAssets))
		fmt.Printf("  %-20s %-15s %15s\n", "Total Liabilities", "", formatMoney(totalLiabilities))
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("  %-20s %-15s %15s\n", "NET WORTH", "", formatMoney(totalAssets-totalLiabilities))
		fmt.Println()
	},
}

var alertsCmd = &cobra.Command{
	Use:   "alerts",
	Short: "View pending alerts",
	Long:  "View and manage financial alerts",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("\n🔔 Pending Alerts")
		fmt.Println(strings.Repeat("─", 60))

		alerts, err := db.GetPendingAlerts()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(alerts) == 0 {
			fmt.Println("  No pending alerts. 🎉")
			fmt.Println()
			return
		}

		severityIcons := map[string]string{
			"info":    "ℹ️",
			"warning": "⚠️",
			"error":   "🔴",
		}

		for _, a := range alerts {
			icon := severityIcons[a.Severity]
			fmt.Printf("\n  %s [#%d] %s\n", icon, a.ID, a.Message)
			fmt.Printf("     Created: %s\n", a.CreatedAt.Format("2006-01-02 15:04"))
		}

		fmt.Println("\n  Acknowledge with: finance alerts ack <id>")
		fmt.Println()
	},
}

var scenarioCmd = &cobra.Command{
	Use:   "scenario [name]",
	Short: "Run financial scenarios",
	Long: `Run financial scenario analysis:
  job-loss   - Calculate runway if you lose your job
  crash      - See portfolio impact of market crash
  inflation  - Calculate purchasing power erosion`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		scenario := args[0]

		switch scenario {
		case "job-loss":
			runJobLossScenario()
		case "crash":
			runCrashScenario(cmd)
		case "inflation":
			runInflationScenario(cmd)
		default:
			fmt.Printf("Unknown scenario: %s\n", scenario)
			fmt.Println("Available: job-loss, crash, inflation")
		}
	},
}

func runJobLossScenario() {
	fmt.Println("\n🚨 Scenario: Job Loss")
	fmt.Println(strings.Repeat("─", 60))

	// Get monthly expenses (needs only)
	monthlyNeeds, _ := db.GetConfig("monthly_needs")
	var needs float64
	fmt.Sscanf(monthlyNeeds, "%f", &needs)
	if needs == 0 {
		needs = 1722 // Default from planning
	}

	// Get current savings/checking balances
	accounts, _ := db.GetAccounts()
	var liquid float64
	for _, a := range accounts {
		if a.Type == "checking" || a.Type == "savings" {
			liquid += a.Balance
		}
	}

	// Calculate runway
	runwayNoUI := 0.0
	if needs > 0 {
		runwayNoUI = liquid / needs
	}

	weeklyUI := 500.0 // Estimated unemployment
	monthlyWithUI := needs - (weeklyUI * 4)
	runwayWithUI := 0.0
	if monthlyWithUI > 0 {
		runwayWithUI = liquid / monthlyWithUI
	} else {
		runwayWithUI = 999 // Effectively infinite
	}

	fmt.Printf("\n📊 Current Situation\n")
	fmt.Printf("  Monthly needs (essentials): $%.0f\n", needs)
	fmt.Printf("  Liquid savings:             $%.0f\n", liquid)

	fmt.Printf("\n⏱️  Runway Analysis\n")
	fmt.Printf("  Without unemployment:  %.1f months\n", runwayNoUI)
	fmt.Printf("  With unemployment:     %.1f months (est. $%.0f/week UI)\n", runwayWithUI, weeklyUI)

	fmt.Printf("\n🎯 Recommendations\n")
	if runwayNoUI < 6 {
		fmt.Println("  ⚠️  Build emergency fund to 6+ months ASAP")
	} else if runwayNoUI < 9 {
		fmt.Println("  📈 On track, continue building to 9 months")
	} else {
		fmt.Println("  ✅ Strong emergency fund position")
	}

	fmt.Println("\n  Expense reduction options:")
	fmt.Println("    • Cancel non-essential subscriptions")
	fmt.Println("    • Reduce dining out budget")
	fmt.Println("    • Pause investment contributions temporarily")
	fmt.Println()
}

func runCrashScenario(cmd *cobra.Command) {
	pct, _ := cmd.Flags().GetInt("pct")
	if pct == 0 {
		pct = 30 // Default 30% crash
	}

	fmt.Printf("\n📉 Scenario: Market Crash (-%d%%)\n", pct)
	fmt.Println(strings.Repeat("─", 60))

	holdings, _ := db.GetHoldings()
	var totalValue float64
	for _, h := range holdings {
		if h.CurrentValue != nil {
			totalValue += *h.CurrentValue
		}
	}

	loss := totalValue * (float64(pct) / 100)
	postCrash := totalValue - loss

	fmt.Printf("\n📊 Portfolio Impact\n")
	fmt.Printf("  Current value:    $%.0f\n", totalValue)
	fmt.Printf("  After -%d%% crash: $%.0f\n", pct, postCrash)
	fmt.Printf("  Paper loss:       -$%.0f\n", loss)

	fmt.Printf("\n📈 Historical Recovery\n")
	fmt.Println("  • 2008 crash (-50%): ~4 years to recover")
	fmt.Println("  • 2020 crash (-34%): ~6 months to recover")
	fmt.Println("  • Average bear market: ~2-3 years to recover")

	fmt.Printf("\n🎯 Recommendations\n")
	fmt.Println("  ✓ Don't panic sell")
	fmt.Println("  ✓ Continue dollar-cost averaging")
	fmt.Println("  ✓ Consider rebalancing if allocation drifts")
	fmt.Println("  ✓ Look for tax-loss harvesting opportunities")
	fmt.Println()
}

func runInflationScenario(cmd *cobra.Command) {
	rate, _ := cmd.Flags().GetFloat64("rate")
	if rate == 0 {
		rate = 8 // Default 8%
	}

	fmt.Printf("\n💸 Scenario: High Inflation (%.1f%%)\n", rate)
	fmt.Println(strings.Repeat("─", 60))

	income, _ := db.GetMonthlyIncome()
	yearlyIncome := income * 12

	erosion1y := yearlyIncome * (rate / 100)
	erosion5y := yearlyIncome * (1 - (1 / (1 + rate/100*5)))

	fmt.Printf("\n📊 Purchasing Power Erosion\n")
	fmt.Printf("  Annual income:        $%.0f\n", yearlyIncome)
	fmt.Printf("  Year 1 erosion:       -$%.0f (%.1f%% loss)\n", erosion1y, rate)
	fmt.Printf("  5-year erosion:       -$%.0f equivalent\n", erosion5y)

	fmt.Printf("\n🛡️  Inflation Protection\n")
	fmt.Println("  • I-Bonds: Up to $10k/year, tracks CPI")
	fmt.Println("  • TIPS: Treasury Inflation-Protected Securities")
	fmt.Println("  • Stocks: Historically outpace inflation long-term")
	fmt.Println("  • Real estate: Property values often rise with inflation")

	fmt.Printf("\n🎯 Recommendations\n")
	fmt.Println("  ✓ Negotiate salary increase to keep pace")
	fmt.Println("  ✓ Max out I-Bond purchases")
	fmt.Println("  ✓ Avoid holding excess cash")
	fmt.Println("  ✓ Lock in fixed-rate debt (mortgages, etc.)")
	fmt.Println()
}

func formatMoney(amount float64) string {
	if amount >= 1000000 {
		return fmt.Sprintf("$%.2fM", amount/1000000)
	} else if amount >= 1000 {
		return fmt.Sprintf("$%.1fk", amount/1000)
	}
	return fmt.Sprintf("$%.2f", amount)
}

func formatAssetClass(class string) string {
	names := map[string]string{
		"us_stocks":     "US Stocks",
		"international": "International",
		"growth":        "Growth/Tech",
		"bonds":         "Bonds",
		"cash":          "Cash",
		"crypto":        "Crypto",
		"other":         "Other",
	}
	if name, ok := names[class]; ok {
		return name
	}
	return class
}

var importCmd = &cobra.Command{
	Use:   "import <file.csv>",
	Short: "Import transactions from CSV",
	Long: `Import transactions from a bank CSV export.

Supported formats: Chase, SoFi, or generic CSV
The format is auto-detected from the headers.

Examples:
  finance import chase_statement.csv --account 1
  finance import sofi_export.csv --account 3`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filepath := args[0]
		accountID, _ := cmd.Flags().GetInt64("account")

		if accountID == 0 {
			// Show accounts and ask which one
			fmt.Println("\n🏦 Available Accounts:")
			accounts, _ := db.GetAccounts()
			for _, a := range accounts {
				fmt.Printf("  [%d] %s (%s)\n", a.ID, a.Name, a.Type)
			}
			fmt.Print("\nEnter account ID: ")
			var input string
			fmt.Scanln(&input)
			accountID, _ = strconv.ParseInt(input, 10, 64)
		}

		if accountID == 0 {
			fmt.Fprintln(os.Stderr, "Error: account ID required")
			return
		}

		fmt.Printf("\n📥 Importing from %s...\n", filepath)

		svc, err := importer.NewImportService(db.DB)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		stats, err := svc.ImportFile(filepath, accountID, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error importing: %v\n", err)
			return
		}

		fmt.Println("\n✅ Import Complete!")
		fmt.Println(strings.Repeat("─", 40))
		fmt.Println(stats.String())
		fmt.Println()
	},
}

var importPDFCmd = &cobra.Command{
	Use:   "import-pdf <file.pdf>",
	Short: "Import transactions from Chase PDF statement",
	Long: `Import transactions from a Chase PDF bank statement.

Supported formats:
  - Chase Credit Card (Freedom, Sapphire, etc.)
  - Chase Checking

The format is auto-detected from the PDF content.

Examples:
  finance import-pdf 20261207-statements-5744-.pdf --account 2
  finance import-pdf docs/*.pdf --account 1`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		accountID, _ := cmd.Flags().GetInt64("account")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		if accountID == 0 && !dryRun {
			// Show accounts and ask which one
			fmt.Println("\n🏦 Available Accounts:")
			accounts, _ := db.GetAccounts()
			for _, a := range accounts {
				fmt.Printf("  [%d] %s (%s)\n", a.ID, a.Name, a.Type)
			}
			fmt.Print("\nEnter account ID (or 0 for dry-run): ")
			var input string
			fmt.Scanln(&input)
			accountID, _ = strconv.ParseInt(input, 10, 64)
			if accountID == 0 {
				dryRun = true
			}
		}

		svc, err := importer.NewImportService(db.DB)
		if err != nil && !dryRun {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		for _, filepath := range args {
			fmt.Printf("\n📄 Processing %s...\n", filepath)

			if dryRun {
				// Just analyze the PDF
				stats, err := importer.AnalyzePDF(filepath)
				if err != nil {
					fmt.Fprintf(os.Stderr, "  ❌ Error: %v\n", err)
					continue
				}
				fmt.Println(stats.String())
			} else {
				// Actually import
				stats, err := svc.ImportPDF(filepath, accountID)
				if err != nil {
					fmt.Fprintf(os.Stderr, "  ❌ Error: %v\n", err)
					continue
				}
				fmt.Println("\n✅ Import Complete!")
				fmt.Println(strings.Repeat("─", 40))
				fmt.Println(stats.String())
			}
		}
		fmt.Println()
	},
}

var analyzePDFCmd = &cobra.Command{
	Use:   "analyze-pdf <file.pdf>",
	Short: "Analyze a Chase PDF statement without importing",
	Long:  "Preview transactions from a Chase PDF statement without importing them.",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		for _, filepath := range args {
			fmt.Printf("\n📄 Analyzing %s...\n", filepath)
			fmt.Println(strings.Repeat("─", 50))

			stats, err := importer.AnalyzePDF(filepath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  ❌ Error: %v\n", err)
				continue
			}
			fmt.Println(stats.String())
		}
		fmt.Println()
	},
}

var categorizeCmd = &cobra.Command{
	Use:   "categorize",
	Short: "Review and categorize transactions",
	Long:  "Review uncategorized transactions and assign categories",
	Run: func(cmd *cobra.Command, args []string) {
		limit, _ := cmd.Flags().GetInt("limit")
		if limit == 0 {
			limit = 20
		}

		svc, err := importer.NewImportService(db.DB)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		uncategorized, err := svc.GetUncategorized(limit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(uncategorized) == 0 {
			fmt.Println("\n✅ All transactions are categorized!")
			return
		}

		// Get categories for display
		categories, _ := db.GetCategories()
		catMap := make(map[int64]string)
		for _, c := range categories {
			catMap[c.ID] = c.Name
		}

		fmt.Printf("\n📋 Uncategorized Transactions (%d)\n", len(uncategorized))
		fmt.Println(strings.Repeat("─", 70))

		for _, tx := range uncategorized {
			amtStr := formatMoney(tx.Amount)
			if tx.Amount < 0 {
				amtStr = fmt.Sprintf("-$%.2f", -tx.Amount)
			}
			fmt.Printf("[%d] %s | %-35s | %10s | %s\n",
				tx.ID, tx.Date, truncate(tx.Description, 35), amtStr, tx.AccountName)
		}

		fmt.Println(strings.Repeat("─", 70))
		fmt.Println("\nCategories:")
		for _, c := range categories {
			fmt.Printf("  [%d] %s\n", c.ID, c.Name)
		}

		fmt.Println("\nTo categorize: finance categorize set <tx_id> <category_id>")
		fmt.Println("To add rule:   finance categorize rule <pattern> <category_id>")
	},
}

var categorizeSetCmd = &cobra.Command{
	Use:   "set <transaction_id> <category_id>",
	Short: "Set category for a transaction",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		txID, _ := strconv.ParseInt(args[0], 10, 64)
		catID, _ := strconv.ParseInt(args[1], 10, 64)

		svc, err := importer.NewImportService(db.DB)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if err := svc.CategorizeTransaction(txID, catID, nil); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("✅ Transaction %d categorized\n", txID)
	},
}

var transactionsCmd = &cobra.Command{
	Use:   "transactions",
	Short: "List recent transactions",
	Run: func(cmd *cobra.Command, args []string) {
		limit, _ := cmd.Flags().GetInt("limit")
		if limit == 0 {
			limit = 20
		}
		month, _ := cmd.Flags().GetString("month")
		if month == "" {
			month = time.Now().Format("2006-01")
		}

		fmt.Printf("\n📋 Transactions for %s\n", month)
		fmt.Println(strings.Repeat("─", 80))

		rows, err := db.DB.Query(`
			SELECT t.date, t.description, t.amount, COALESCE(c.name, '—') as category, a.name
			FROM transactions t
			LEFT JOIN categories c ON t.category_id = c.id
			JOIN accounts a ON t.account_id = a.id
			WHERE strftime('%Y-%m', t.date) = ?
			ORDER BY t.date DESC
			LIMIT ?
		`, month, limit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}
		defer rows.Close()

		var total float64
		count := 0
		for rows.Next() {
			var date, desc, category, account string
			var amount float64
			rows.Scan(&date, &desc, &amount, &category, &account)

			amtStr := fmt.Sprintf("$%.2f", amount)
			if amount < 0 {
				amtStr = fmt.Sprintf("-$%.2f", -amount)
				total += amount
			} else {
				total += amount
			}

			fmt.Printf("%s | %-30s | %10s | %-15s | %s\n",
				date, truncate(desc, 30), amtStr, category, account)
			count++
		}

		fmt.Println(strings.Repeat("─", 80))
		fmt.Printf("Showing %d transactions | Net: $%.2f\n\n", count, total)
	},
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func init() {
	rootCmd.AddCommand(budgetCmd)
	rootCmd.AddCommand(investCmd)
	rootCmd.AddCommand(goalsCmd)
	rootCmd.AddCommand(accountsCmd)
	rootCmd.AddCommand(alertsCmd)
	rootCmd.AddCommand(scenarioCmd)
	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(importPDFCmd)
	rootCmd.AddCommand(analyzePDFCmd)
	rootCmd.AddCommand(categorizeCmd)
	rootCmd.AddCommand(transactionsCmd)

	categorizeCmd.AddCommand(categorizeSetCmd)

	importCmd.Flags().Int64("account", 0, "Account ID to import into")
	importPDFCmd.Flags().Int64("account", 0, "Account ID to import into")
	importPDFCmd.Flags().Bool("dry-run", false, "Analyze without importing")
	categorizeCmd.Flags().Int("limit", 20, "Number of transactions to show")
	transactionsCmd.Flags().Int("limit", 20, "Number of transactions to show")
	transactionsCmd.Flags().String("month", "", "Month to show (YYYY-MM)")

	scenarioCmd.Flags().Int("pct", 30, "Crash percentage for crash scenario")
	scenarioCmd.Flags().Float64("rate", 8, "Inflation rate for inflation scenario")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
