package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dr-lol/finance-report/internal/db"
	"github.com/dr-lol/finance-report/internal/importer"
	"github.com/xuri/excelize/v2"
)

func main() {
	// Initialize database
	if err := db.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create router
	mux := http.NewServeMux()

	// CORS middleware
	corsHandler := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			h(w, r)
		}
	}

	// API endpoints
	mux.HandleFunc("/api/overview", corsHandler(handleOverview))
	mux.HandleFunc("/api/transactions", corsHandler(handleTransactions))
	mux.HandleFunc("/api/budget", corsHandler(handleBudget))
	mux.HandleFunc("/api/goals", corsHandler(handleGoals))
	mux.HandleFunc("/api/accounts", corsHandler(handleAccounts))
	mux.HandleFunc("/api/alerts", corsHandler(handleAlerts))
	mux.HandleFunc("/api/categories", corsHandler(handleCategories))
	mux.HandleFunc("/api/sync", corsHandler(handleSync))
	mux.HandleFunc("/api/holdings", corsHandler(handleHoldings))
	mux.HandleFunc("/api/allocation", corsHandler(handleAllocation))
	mux.HandleFunc("/api/contributions", corsHandler(handleContributions))
	mux.HandleFunc("/api/months", corsHandler(handleMonths))
	mux.HandleFunc("/api/trends", corsHandler(handleTrends))
	mux.HandleFunc("/api/category-transactions", corsHandler(handleCategoryTransactions))
	mux.HandleFunc("/api/insights", corsHandler(handleInsights))

	addr := ":8080"
	fmt.Printf("Finance API server running on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

type OverviewResponse struct {
	NetWorth     NetWorthData     `json:"netWorth"`
	MonthlyStats MonthlyStatsData `json:"monthlyStats"`
	BudgetByType BudgetTypeData   `json:"budgetByType"`
}

type NetWorthData struct {
	Assets      float64 `json:"assets"`
	Liabilities float64 `json:"liabilities"`
	Total       float64 `json:"total"`
}

type MonthlyStatsData struct {
	Income          float64 `json:"income"`
	Spent           float64 `json:"spent"`
	Saved           float64 `json:"saved"`
	SavingsRate     float64 `json:"savingsRate"`
	SavingsWithMatch float64 `json:"savingsWithMatch"`
	SavingsRateWithMatch float64 `json:"savingsRateWithMatch"`
}

type BudgetTypeData struct {
	Needs   BudgetItem `json:"needs"`
	Wants   BudgetItem `json:"wants"`
	Savings BudgetItem `json:"savings"`
}

type BudgetItem struct {
	Budget float64 `json:"budget"`
	Spent  float64 `json:"spent"`
	Pct    float64 `json:"pct"`
}

func handleOverview(w http.ResponseWriter, r *http.Request) {
	// Get current month
	month := time.Now().Format("2006-01")

	// Net worth
	assets, liabilities, total, err := db.GetNetWorth()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Monthly income
	income, _ := db.GetMonthlyIncome()
	if income == 0 {
		income = 6390 // Default
	}

	// Get spending by type
	totals, _ := db.GetTotalByType(month)
	needsSpent := totals["needs"]
	wantsSpent := totals["wants"]
	savingsSpent := totals["savings"]

	totalSpent := needsSpent + wantsSpent

	// Calculate savings - use actual transaction data where available
	// Pre-tax deductions (not in bank statements - must use config)
	contrib401k := getConfigFloat("savings_401k_per_check", 260) * 2
	contrib401kMatch := getConfigFloat("savings_401k_match_per_check", 260) * 2

	// Post-tax contributions - calculate from actual transactions this month
	contribBetterment := getMonthlyContributions(month, "betterment")
	contribRobinhood := getMonthlyContributions(month, "robinhood")
	contribSoFiSavings := getMonthlyContributions(month, "sofi_savings")

	// Employee savings (what you contribute)
	employeeSavings := contrib401k + contribBetterment + contribRobinhood + contribSoFiSavings
	// Total with employer match
	totalSavingsWithMatch := employeeSavings + contrib401kMatch

	savingsRate := 0.0
	savingsRateWithMatch := 0.0
	if income > 0 {
		savingsRate = (employeeSavings / income) * 100
		savingsRateWithMatch = (totalSavingsWithMatch / income) * 100
	}

	// Get budget totals by type
	categories, _ := db.GetCategories()
	needsBudget, wantsBudget, savingsBudget := 0.0, 0.0, 0.0
	for _, c := range categories {
		switch c.Type {
		case "needs":
			needsBudget += c.MonthlyBudget
		case "wants":
			wantsBudget += c.MonthlyBudget
		case "savings":
			savingsBudget += c.MonthlyBudget
		}
	}

	resp := OverviewResponse{
		NetWorth: NetWorthData{
			Assets:      assets,
			Liabilities: liabilities,
			Total:       total,
		},
		MonthlyStats: MonthlyStatsData{
			Income:               income,
			Spent:                totalSpent,
			Saved:                employeeSavings,
			SavingsRate:          savingsRate,
			SavingsWithMatch:     totalSavingsWithMatch,
			SavingsRateWithMatch: savingsRateWithMatch,
		},
		BudgetByType: BudgetTypeData{
			Needs:   BudgetItem{Budget: needsBudget, Spent: needsSpent, Pct: safePct(needsSpent, needsBudget)},
			Wants:   BudgetItem{Budget: wantsBudget, Spent: wantsSpent, Pct: safePct(wantsSpent, wantsBudget)},
			Savings: BudgetItem{Budget: savingsBudget, Spent: savingsSpent, Pct: safePct(savingsSpent, savingsBudget)},
		},
	}

	writeJSON(w, resp)
}

func getConfigFloat(key string, defaultVal float64) float64 {
	val, err := db.GetConfig(key)
	if err != nil || val == "" {
		return defaultVal
	}
	var f float64
	fmt.Sscanf(val, "%f", &f)
	return f
}

func safePct(spent, budget float64) float64 {
	if budget == 0 {
		return 0
	}
	return (spent / budget) * 100
}

// getMonthlyContributions calculates actual monthly contributions from transactions
// accountType can be: "betterment", "robinhood", "sofi_savings"
func getMonthlyContributions(month string, accountType string) float64 {
	var total float64
	var query string

	switch accountType {
	case "betterment":
		// Betterment contributions (Roth IRA + HSA) show as negative amounts (debits from checking)
		query = `
			SELECT COALESCE(SUM(ABS(amount)), 0)
			FROM transactions
			WHERE LOWER(description) LIKE '%betterment%'
			  AND amount < 0
			  AND strftime('%Y-%m', date) = ?
		`
	case "robinhood":
		// Robinhood contributions show as debits
		query = `
			SELECT COALESCE(SUM(ABS(amount)), 0)
			FROM transactions
			WHERE LOWER(description) LIKE '%robinhood%'
			  AND amount < 0
			  AND strftime('%Y-%m', date) = ?
		`
	case "sofi_savings":
		// Transfers to SoFi Savings (positive amounts on savings account)
		query = `
			SELECT COALESCE(SUM(amount), 0)
			FROM transactions t
			JOIN accounts a ON t.account_id = a.id
			WHERE a.name LIKE '%SoFi Savings%'
			  AND t.amount > 0
			  AND strftime('%Y-%m', t.date) = ?
		`
	default:
		return 0
	}

	db.DB.QueryRow(query, month).Scan(&total)
	return total
}

type TransactionRow struct {
	ID          int64   `json:"id"`
	Date        string  `json:"date"`
	Description string  `json:"desc"`
	Category    string  `json:"category"`
	Amount      float64 `json:"amount"`
}

func handleTransactions(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`
		SELECT t.id, t.date, t.description, COALESCE(c.name, 'Uncategorized') as cat, t.amount
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		ORDER BY t.date DESC
		LIMIT 100
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var txns []TransactionRow
	for rows.Next() {
		var t TransactionRow
		rows.Scan(&t.ID, &t.Date, &t.Description, &t.Category, &t.Amount)
		// Format date
		if len(t.Date) >= 10 {
			t.Date = t.Date[:10]
		}
		txns = append(txns, t)
	}

	if txns == nil {
		txns = []TransactionRow{}
	}

	writeJSON(w, txns)
}

type CategoryBudget struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Budget  float64 `json:"budget"`
	Spent   float64 `json:"spent"`
	Pct     float64 `json:"pct"`
	Color   string  `json:"color"`
}

func handleBudget(w http.ResponseWriter, r *http.Request) {
	// Get month from query param, default to current month
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	summaries, err := db.GetBudgetSummary(month)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var budgets []CategoryBudget
	for _, s := range summaries {
		budgets = append(budgets, CategoryBudget{
			Name:   s.Category,
			Type:   s.Type,
			Budget: s.Planned,
			Spent:  s.Actual,
			Pct:    s.PercentUsed,
			Color:  s.Color,
		})
	}

	if budgets == nil {
		budgets = []CategoryBudget{}
	}

	writeJSON(w, budgets)
}

type GoalResponse struct {
	Name    string  `json:"name"`
	Current float64 `json:"current"`
	Target  float64 `json:"target"`
	Pct     float64 `json:"pct"`
	Status  string  `json:"status"`
}

func handleGoals(w http.ResponseWriter, r *http.Request) {
	// Reconcile goals with actual account data before returning
	db.ReconcileGoals()

	progress, err := db.GetGoalProgress()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var goals []GoalResponse
	for _, g := range progress {
		goals = append(goals, GoalResponse{
			Name:    g.Name,
			Current: g.CurrentAmount,
			Target:  g.TargetAmount,
			Pct:     g.PercentComplete,
			Status:  g.Status,
		})
	}

	if goals == nil {
		goals = []GoalResponse{}
	}

	writeJSON(w, goals)
}

type AccountResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Institution string  `json:"institution"`
	Balance     float64 `json:"balance"`
}

func handleAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := db.GetAccounts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var resp []AccountResponse
	for _, a := range accounts {
		resp = append(resp, AccountResponse{
			ID:          a.ID,
			Name:        a.Name,
			Type:        a.Type,
			Institution: a.Institution,
			Balance:     a.Balance,
		})
	}

	if resp == nil {
		resp = []AccountResponse{}
	}

	writeJSON(w, resp)
}

type AlertResponse struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func handleAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := db.GetPendingAlerts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var resp []AlertResponse
	for _, a := range alerts {
		resp = append(resp, AlertResponse{
			ID:       a.ID,
			Type:     a.Type,
			Severity: a.Severity,
			Message:  a.Message,
		})
	}

	if resp == nil {
		resp = []AlertResponse{}
	}

	writeJSON(w, resp)
}

func handleCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := db.GetCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, categories)
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

type SyncResponse struct {
	Success          bool             `json:"success"`
	AccountsUpdated  int              `json:"accountsUpdated"`
	AccountBalances  []AccountBalance `json:"accountBalances"`
	FilesImported    int              `json:"filesImported"`
	ImportedFiles    []string         `json:"importedFiles"`
	PendingFiles     []string         `json:"pendingFiles"`
	TransactionsNew  int              `json:"transactionsNew"`
	NetWorth         float64          `json:"netWorth"`
	Errors           []string         `json:"errors"`
}

type AccountBalance struct {
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

func handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result := SyncResponse{
		Success:         true,
		AccountBalances: []AccountBalance{},
		ImportedFiles:   []string{},
		PendingFiles:    []string{},
		Errors:          []string{},
	}

	// Get user home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to get home dir: %v", err))
	}

	// 1. Sync Bills.xlsx from Desktop
	billsPath := filepath.Join(homeDir, "Desktop", "Bills.xlsx")
	if _, err := os.Stat(billsPath); err == nil {
		balances, err := syncBillsFile(billsPath)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Bills sync error: %v", err))
		} else {
			result.AccountBalances = balances
			result.AccountsUpdated = len(balances)

			// Calculate net worth
			for _, b := range balances {
				result.NetWorth += b.Balance
			}
		}
	} else {
		result.Errors = append(result.Errors, "Bills.xlsx not found on Desktop")
	}

	// 2. Check import folder for new files
	importPath := "import"
	entries, err := os.ReadDir(importPath)
	if err != nil {
		if !os.IsNotExist(err) {
			result.Errors = append(result.Errors, fmt.Sprintf("Import folder error: %v", err))
		}
	} else {
		// Get Chase Checking account ID for imports
		var accountID int64 = 1 // Default to Chase Checking

		importService, err := importer.NewImportService(db.DB)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Import service error: %v", err))
			writeJSON(w, result)
			return
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			name := entry.Name()
			ext := filepath.Ext(name)

			// Skip temp files
			if name[0] == '~' || name[0] == '.' {
				continue
			}

			fullPath := filepath.Join(importPath, name)

			switch ext {
			case ".pdf":
				stats, err := importService.ImportPDF(fullPath, accountID)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("PDF import %s: %v", name, err))
				} else {
					result.ImportedFiles = append(result.ImportedFiles, name)
					result.TransactionsNew += stats.Imported
					result.FilesImported++

					// Move to processed folder
					processedPath := filepath.Join(importPath, "processed")
					os.MkdirAll(processedPath, 0755)
					os.Rename(fullPath, filepath.Join(processedPath, name))
				}

			case ".csv":
				// Check if it's a Robinhood holdings file
				isRobinhood := strings.Contains(strings.ToLower(name), "robinhood") ||
					strings.Contains(strings.ToLower(name), "holdings")

				if isRobinhood {
					// Import as holdings, not transactions
					holdings, err := importer.ParseRobinhoodCSV(fullPath)
					if err != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("Robinhood import %s: %v", name, err))
					} else {
						// Get Robinhood account ID
						var robinhoodID int64
						db.DB.QueryRow("SELECT id FROM accounts WHERE name = 'Robinhood'").Scan(&robinhoodID)

						// Clear existing Robinhood holdings
						db.DB.Exec("DELETE FROM holdings WHERE account_id = ?", robinhoodID)

						// Insert new holdings
						for _, h := range holdings {
							assetClass := importer.GuessAssetClass(h.Symbol)
							db.DB.Exec(`
								INSERT INTO holdings (account_id, symbol, name, shares, current_value, asset_class, last_updated)
								VALUES (?, ?, ?, ?, ?, ?, datetime('now'))
							`, robinhoodID, h.Symbol, h.Name, h.Quantity, h.TotalValue, assetClass)
						}

						result.ImportedFiles = append(result.ImportedFiles, name)
						result.FilesImported++

						// Move to processed
						processedPath := filepath.Join(importPath, "processed")
						os.MkdirAll(processedPath, 0755)
						os.Rename(fullPath, filepath.Join(processedPath, name))
					}
				} else {
					// Regular transaction CSV
					stats, err := importService.ImportFile(fullPath, accountID, nil)
					if err != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("CSV import %s: %v", name, err))
					} else {
						result.ImportedFiles = append(result.ImportedFiles, name)
						result.TransactionsNew += stats.Imported
						result.FilesImported++

						// Move to processed folder
						processedPath := filepath.Join(importPath, "processed")
						os.MkdirAll(processedPath, 0755)
						os.Rename(fullPath, filepath.Join(processedPath, name))
					}
				}

			default:
				result.PendingFiles = append(result.PendingFiles, name)
			}
		}
	}

	if len(result.Errors) > 0 {
		result.Success = false
	}

	writeJSON(w, result)
}

func syncBillsFile(billsPath string) ([]AccountBalance, error) {
	f, err := excelize.OpenFile(billsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Bills.xlsx: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets found")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}

	// Known account mappings from the spreadsheet structure
	// Based on observed structure, accounts are in specific cells
	accounts := map[string]float64{}

	// Scan for account values
	for _, row := range rows {
		rowStr := ""
		for _, cell := range row {
			rowStr += cell + " "
		}

		// Look for specific patterns
		for i, cell := range row {
			cell = trimCell(cell)

			// Match known account labels
			switch cell {
			case "Chase":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 0 && val < 100000 { // Sanity check
						accounts["Chase Checking"] = val
					}
				}
			case "401k":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 50000 { // 401k should be large
						accounts["Voya 401k"] = val
					}
				}
			case "Stocks":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 1000 && val < 100000 {
						accounts["Robinhood"] = val
					}
				}
			case "Roth IRA":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 1000 && val < 50000 {
						accounts["Betterment Roth IRA"] = val
					}
				}
			case "Sofi":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 1000 && val < 100000 {
						accounts["SoFi Savings"] = val
					}
				}
			case "HSA":
				if i+1 < len(row) {
					val := parseAmount(row[i+1])
					if val > 100 && val < 20000 {
						accounts["Betterment HSA"] = val
					}
				}
			}
		}
	}

	// Update database
	var result []AccountBalance
	for name, balance := range accounts {
		_, err := db.DB.Exec("UPDATE accounts SET balance = ? WHERE name = ?", balance, name)
		if err != nil {
			continue
		}
		result = append(result, AccountBalance{Name: name, Balance: balance})
	}

	return result, nil
}

func trimCell(s string) string {
	s = string([]rune(s))
	// Remove whitespace and special chars
	result := ""
	for _, r := range s {
		if r >= 32 && r < 127 {
			result += string(r)
		}
	}
	return result
}

func parseAmount(s string) float64 {
	// Remove $, commas, spaces
	result := ""
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' {
			result += string(r)
		}
	}
	var val float64
	fmt.Sscanf(result, "%f", &val)
	return val
}

type HoldingResponse struct {
	Account    string  `json:"account"`
	Symbol     string  `json:"symbol"`
	Name       string  `json:"name"`
	Shares     float64 `json:"shares"`
	Value      float64 `json:"value"`
	AssetClass string  `json:"assetClass"`
}

func handleHoldings(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`
		SELECT a.name as account, h.symbol, h.name, h.shares, COALESCE(h.current_value, 0), COALESCE(h.asset_class, 'other')
		FROM holdings h
		JOIN accounts a ON h.account_id = a.id
		ORDER BY h.current_value DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var holdings []HoldingResponse
	for rows.Next() {
		var h HoldingResponse
		rows.Scan(&h.Account, &h.Symbol, &h.Name, &h.Shares, &h.Value, &h.AssetClass)
		holdings = append(holdings, h)
	}

	if holdings == nil {
		holdings = []HoldingResponse{}
	}

	writeJSON(w, holdings)
}

type AllocationResponse struct {
	AssetClass string  `json:"assetClass"`
	Target     float64 `json:"target"`
	Actual     float64 `json:"actual"`
	Value      float64 `json:"value"`
}

func handleAllocation(w http.ResponseWriter, r *http.Request) {
	// Get target allocations
	targets := make(map[string]float64)
	targetRows, _ := db.DB.Query("SELECT asset_class, target_percent FROM target_allocation")
	for targetRows.Next() {
		var class string
		var pct float64
		targetRows.Scan(&class, &pct)
		targets[class] = pct
	}
	targetRows.Close()

	// Get actual allocations from holdings
	var totalValue float64
	valueByClass := make(map[string]float64)

	holdingRows, _ := db.DB.Query("SELECT COALESCE(asset_class, 'other'), SUM(COALESCE(current_value, 0)) FROM holdings GROUP BY asset_class")
	for holdingRows.Next() {
		var class string
		var value float64
		holdingRows.Scan(&class, &value)
		valueByClass[class] = value
		totalValue += value
	}
	holdingRows.Close()

	// Build response
	var allocations []AllocationResponse
	for class, target := range targets {
		value := valueByClass[class]
		actual := 0.0
		if totalValue > 0 {
			actual = (value / totalValue) * 100
		}
		allocations = append(allocations, AllocationResponse{
			AssetClass: class,
			Target:     target,
			Actual:     actual,
			Value:      value,
		})
	}

	// Add any classes that have holdings but no target
	for class, value := range valueByClass {
		if _, ok := targets[class]; !ok {
			actual := 0.0
			if totalValue > 0 {
				actual = (value / totalValue) * 100
			}
			allocations = append(allocations, AllocationResponse{
				AssetClass: class,
				Target:     0,
				Actual:     actual,
				Value:      value,
			})
		}
	}

	if allocations == nil {
		allocations = []AllocationResponse{}
	}

	writeJSON(w, allocations)
}

type ContributionResponse struct {
	AccountType string  `json:"accountType"`
	AccountName string  `json:"accountName"`
	Limit       float64 `json:"limit"`
	Contributed float64 `json:"contributed"`
	Remaining   float64 `json:"remaining"`
	Pct         float64 `json:"pct"`
}

func handleContributions(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Format("2006")

	// 2026 IRS limits
	limits := map[string]float64{
		"401k":     23000,
		"roth_ira": 7000,
		"hsa":      4150,
	}

	// Get Betterment contributions (Roth IRA + HSA combined)
	var bettermentTotal float64
	db.DB.QueryRow(`
		SELECT COALESCE(SUM(ABS(amount)), 0)
		FROM transactions
		WHERE LOWER(description) LIKE '%betterment%'
		  AND amount < 0
		  AND strftime('%Y', date) = ?
	`, year).Scan(&bettermentTotal)

	// Get Robinhood contributions
	var robinhoodTotal float64
	db.DB.QueryRow(`
		SELECT COALESCE(SUM(ABS(amount)), 0)
		FROM transactions
		WHERE LOWER(description) LIKE '%robinhood debits%'
		  AND amount < 0
		  AND strftime('%Y', date) = ?
	`, year).Scan(&robinhoodTotal)

	// Split Betterment between Roth IRA and HSA based on account balances
	var rothBalance, hsaBalance float64
	db.DB.QueryRow("SELECT balance FROM accounts WHERE type = 'roth_ira'").Scan(&rothBalance)
	db.DB.QueryRow("SELECT balance FROM accounts WHERE type = 'hsa'").Scan(&hsaBalance)

	totalBettermentAccounts := rothBalance + hsaBalance
	rothPct := 0.7  // Default 70% to Roth if no balance data
	if totalBettermentAccounts > 0 {
		rothPct = rothBalance / totalBettermentAccounts
	}

	rothContributed := bettermentTotal * rothPct
	hsaContributed := bettermentTotal * (1 - rothPct)

	// Build response
	var contributions []ContributionResponse

	// Roth IRA
	rothLimit := limits["roth_ira"]
	contributions = append(contributions, ContributionResponse{
		AccountType: "roth_ira",
		AccountName: "Roth IRA",
		Limit:       rothLimit,
		Contributed: rothContributed,
		Remaining:   rothLimit - rothContributed,
		Pct:         (rothContributed / rothLimit) * 100,
	})

	// HSA
	hsaLimit := limits["hsa"]
	contributions = append(contributions, ContributionResponse{
		AccountType: "hsa",
		AccountName: "HSA",
		Limit:       hsaLimit,
		Contributed: hsaContributed,
		Remaining:   hsaLimit - hsaContributed,
		Pct:         (hsaContributed / hsaLimit) * 100,
	})

	// 401k - from payroll, we don't have this data so show limit only
	contributions = append(contributions, ContributionResponse{
		AccountType: "401k",
		AccountName: "401(k)",
		Limit:       limits["401k"],
		Contributed: 0, // Would need payroll data
		Remaining:   limits["401k"],
		Pct:         0,
	})

	// Brokerage (Robinhood) - no limit
	contributions = append(contributions, ContributionResponse{
		AccountType: "brokerage",
		AccountName: "Brokerage (Robinhood)",
		Limit:       0,
		Contributed: robinhoodTotal,
		Remaining:   0,
		Pct:         0,
	})

	writeJSON(w, contributions)
}

type MonthResponse struct {
	Month        string  `json:"month"`
	Label        string  `json:"label"`
	Transactions int     `json:"transactions"`
	TotalSpent   float64 `json:"totalSpent"`
}

func handleMonths(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`
		SELECT
			strftime('%Y-%m', date) as month,
			COUNT(*) as cnt,
			COALESCE(SUM(ABS(amount)), 0) as total
		FROM transactions
		WHERE amount < 0
		GROUP BY month
		ORDER BY month DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var months []MonthResponse
	for rows.Next() {
		var m MonthResponse
		rows.Scan(&m.Month, &m.Transactions, &m.TotalSpent)

		// Parse month for label
		t, err := time.Parse("2006-01", m.Month)
		if err == nil {
			m.Label = t.Format("January 2006")
		} else {
			m.Label = m.Month
		}

		months = append(months, m)
	}

	if months == nil {
		months = []MonthResponse{}
	}

	writeJSON(w, months)
}

type TrendMonth struct {
	Month      string             `json:"month"`
	Label      string             `json:"label"`
	Total      float64            `json:"total"`
	ByType     map[string]float64 `json:"byType"`
	ByCategory map[string]float64 `json:"byCategory"`
}

type TrendsResponse struct {
	Months      []TrendMonth     `json:"months"`
	Categories  []string         `json:"categories"`
	AvgMonthly  float64          `json:"avgMonthly"`
	Trend       string           `json:"trend"` // "up", "down", "stable"
	TrendPct    float64          `json:"trendPct"`
	Historical  []QuarterSummary `json:"historical,omitempty"`
	LoanHistory []LoanSnapshot   `json:"loanHistory,omitempty"`
}

type QuarterSummary struct {
	Quarter   string  `json:"quarter"` // e.g. "2025_Q4"
	Year      int     `json:"year"`
	Q         int     `json:"q"`
	BillTotal float64 `json:"billTotal"`
	Income    float64 `json:"income"`
}

type LoanSnapshot struct {
	Quarter  string  `json:"quarter"`
	Mortgage float64 `json:"mortgage"`
	Car      float64 `json:"car"`
}

func handleTrends(w http.ResponseWriter, r *http.Request) {
	// Get spending by month for the last 12 months
	rows, err := db.DB.Query(`
		WITH monthly AS (
			SELECT
				strftime('%Y-%m', t.date) as month,
				c.name as category,
				c.type as cat_type,
				SUM(CASE
					WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
					WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
					ELSE 0
				END) as spent
			FROM transactions t
			JOIN categories c ON t.category_id = c.id
			JOIN accounts a ON t.account_id = a.id
			WHERE c.name NOT IN ('CC Payment', 'Transfer', 'Income', 'Shared Expenses')
			GROUP BY month, c.name, c.type
		)
		SELECT month, category, cat_type, spent
		FROM monthly
		ORDER BY month DESC, spent DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Build monthly data
	monthData := make(map[string]*TrendMonth)
	categorySet := make(map[string]bool)

	for rows.Next() {
		var month, category, catType string
		var spent float64
		rows.Scan(&month, &category, &catType, &spent)

		if _, ok := monthData[month]; !ok {
			t, _ := time.Parse("2006-01", month)
			monthData[month] = &TrendMonth{
				Month:      month,
				Label:      t.Format("Jan 2006"),
				Total:      0,
				ByType:     make(map[string]float64),
				ByCategory: make(map[string]float64),
			}
		}

		m := monthData[month]
		m.Total += spent
		m.ByType[catType] += spent
		m.ByCategory[category] += spent
		categorySet[category] = true
	}

	// Convert to sorted slice
	var months []TrendMonth
	for _, m := range monthData {
		months = append(months, *m)
	}

	// Sort by month descending
	sort.Slice(months, func(i, j int) bool {
		return months[i].Month > months[j].Month
	})

	// Limit to 12 months
	if len(months) > 12 {
		months = months[:12]
	}

	// Get category list
	var categories []string
	for cat := range categorySet {
		categories = append(categories, cat)
	}
	sort.Strings(categories)

	// Calculate average and trend
	var total float64
	for _, m := range months {
		total += m.Total
	}
	avgMonthly := 0.0
	if len(months) > 0 {
		avgMonthly = total / float64(len(months))
	}

	// Trend: compare last 3 months avg vs previous 3 months
	trend := "stable"
	trendPct := 0.0
	if len(months) >= 6 {
		recent := (months[0].Total + months[1].Total + months[2].Total) / 3
		previous := (months[3].Total + months[4].Total + months[5].Total) / 3
		if previous > 0 {
			trendPct = ((recent - previous) / previous) * 100
			if trendPct > 5 {
				trend = "up"
			} else if trendPct < -5 {
				trend = "down"
			}
		}
	}

	// Reverse for chronological order in charts
	for i, j := 0, len(months)-1; i < j; i, j = i+1, j-1 {
		months[i], months[j] = months[j], months[i]
	}

	// Load historical data from Bills.xlsx
	historical, loanHistory := loadHistoricalData()

	resp := TrendsResponse{
		Months:      months,
		Categories:  categories,
		AvgMonthly:  avgMonthly,
		Trend:       trend,
		TrendPct:    trendPct,
		Historical:  historical,
		LoanHistory: loanHistory,
	}

	writeJSON(w, resp)
}

// loadHistoricalData reads quarterly summaries from Bills.xlsx
func loadHistoricalData() ([]QuarterSummary, []LoanSnapshot) {
	billsPath := filepath.Join(os.Getenv("USERPROFILE"), "Desktop", "Bills.xlsx")
	f, err := excelize.OpenFile(billsPath)
	if err != nil {
		// File not found or can't be read - return empty
		return nil, nil
	}
	defer f.Close()

	var historical []QuarterSummary
	var loanHistory []LoanSnapshot

	// Process quarterly sheets
	for _, sheet := range f.GetSheetList() {
		// Parse quarter format like "2025_Q4"
		var year, q int
		if _, err := fmt.Sscanf(sheet, "%d_Q%d", &year, &q); err != nil {
			continue // Skip non-quarter sheets
		}

		rows, err := f.GetRows(sheet)
		if err != nil || len(rows) < 15 {
			continue
		}

		var billTotal, income, mortgage, car float64

		// Look for data in first 20 rows
		for i, row := range rows {
			if i > 25 || len(row) < 2 {
				continue
			}

			// Row 10 typically has "Total" with bill sum
			if len(row) > 1 && strings.ToLower(strings.TrimSpace(row[0])) == "total" {
				billTotal = parseNumber(row[1])
			}

			// Look for per-check income (usually "Per Check" or "Per check" or "Earnings")
			if len(row) > 1 {
				label := strings.ToLower(strings.TrimSpace(row[0]))
				if strings.Contains(label, "per check") || strings.Contains(label, "earnings") {
					income = parseNumber(row[1])
				}
			}

			// Look for mortgage balance (usually row 2, column F or similar with "$XX,XXX.XX")
			if i == 1 && len(row) > 5 {
				// Check columns for mortgage balance
				for _, cell := range row[4:] {
					if strings.HasPrefix(cell, "$") && strings.Contains(cell, ",") {
						mortgage = parseNumber(cell)
						break
					}
				}
			}

			// Look for car loan balance
			if i == 2 && len(row) > 5 {
				for _, cell := range row[4:] {
					if strings.HasPrefix(cell, "$") {
						car = parseNumber(cell)
						break
					}
				}
			}
		}

		if billTotal > 0 || income > 0 {
			historical = append(historical, QuarterSummary{
				Quarter:   sheet,
				Year:      year,
				Q:         q,
				BillTotal: billTotal,
				Income:    income,
			})
		}

		if mortgage > 0 || car > 0 {
			loanHistory = append(loanHistory, LoanSnapshot{
				Quarter:  sheet,
				Mortgage: mortgage,
				Car:      car,
			})
		}
	}

	// Sort by year/quarter descending
	sort.Slice(historical, func(i, j int) bool {
		if historical[i].Year != historical[j].Year {
			return historical[i].Year > historical[j].Year
		}
		return historical[i].Q > historical[j].Q
	})

	sort.Slice(loanHistory, func(i, j int) bool {
		return loanHistory[i].Quarter > loanHistory[j].Quarter
	})

	return historical, loanHistory
}

// parseNumber extracts a number from a string like "$1,234.56" or "1234"
func parseNumber(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	var val float64
	fmt.Sscanf(s, "%f", &val)
	return val
}

type CategoryTransaction struct {
	ID       int64   `json:"id"`
	Date     string  `json:"date"`
	Desc     string  `json:"desc"`
	Amount   float64 `json:"amount"`
	Merchant string  `json:"merchant"`
}

type CategoryDrilldownResponse struct {
	Category     string                `json:"category"`
	Month        string                `json:"month"`
	Total        float64               `json:"total"`
	Count        int                   `json:"count"`
	Transactions []CategoryTransaction `json:"transactions"`
}

func handleCategoryTransactions(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	month := r.URL.Query().Get("month")

	if category == "" || month == "" {
		http.Error(w, "category and month parameters required", http.StatusBadRequest)
		return
	}

	// Get transactions for this category and month
	rows, err := db.DB.Query(`
		SELECT t.id, t.date, t.description, t.amount, COALESCE(t.merchant, '')
		FROM transactions t
		JOIN categories c ON t.category_id = c.id
		JOIN accounts a ON t.account_id = a.id
		WHERE c.name = ?
		  AND strftime('%Y-%m', t.date) = ?
		  AND (
		      (a.type = 'credit' AND t.amount > 0) OR
		      (a.type IN ('checking', 'savings') AND t.amount < 0)
		  )
		ORDER BY t.date DESC, ABS(t.amount) DESC
	`, category, month)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []CategoryTransaction
	var total float64
	for rows.Next() {
		var tx CategoryTransaction
		var dateStr string
		rows.Scan(&tx.ID, &dateStr, &tx.Desc, &tx.Amount, &tx.Merchant)

		// Parse and format date
		if t, err := time.Parse("2006-01-02T15:04:05Z", dateStr); err == nil {
			tx.Date = t.Format("Jan 2")
		} else if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			tx.Date = t.Format("Jan 2")
		} else {
			tx.Date = dateStr[:10]
		}

		// Normalize amount to positive for display
		if tx.Amount < 0 {
			tx.Amount = -tx.Amount
		}

		total += tx.Amount
		transactions = append(transactions, tx)
	}

	if transactions == nil {
		transactions = []CategoryTransaction{}
	}

	resp := CategoryDrilldownResponse{
		Category:     category,
		Month:        month,
		Total:        total,
		Count:        len(transactions),
		Transactions: transactions,
	}

	writeJSON(w, resp)
}

// ============================================================================
// Insights API
// ============================================================================

type InsightsResponse struct {
	HealthScore     HealthScore       `json:"healthScore"`
	GoalAssessments []GoalAssessment  `json:"goalAssessments"`
	BudgetWarnings  []BudgetWarning   `json:"budgetWarnings"`
	SpendingTrend   SpendingTrend     `json:"spendingTrend"`
	Recommendations []Recommendation  `json:"recommendations"`
	Opportunities   []Opportunity     `json:"opportunities"`
}

type HealthScore struct {
	Score      float64          `json:"score"`      // 0-10
	Grade      string           `json:"grade"`      // A, B, C, D, F
	Components []ScoreComponent `json:"components"`
}

type ScoreComponent struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`  // 0-10
	Weight float64 `json:"weight"` // 0-1
	Detail string  `json:"detail"`
}

type GoalAssessment struct {
	Name           string  `json:"name"`
	Status         string  `json:"status"` // "on-track", "needs-attention", "complete", "not-started"
	PercentComplete float64 `json:"percentComplete"`
	MonthsToGoal   int     `json:"monthsToGoal"`
	EstCompletion  string  `json:"estCompletion"`
	Advice         string  `json:"advice"`
}

type BudgetWarning struct {
	Category   string  `json:"category"`
	Severity   string  `json:"severity"` // "critical", "warning"
	Spent      float64 `json:"spent"`
	Budget     float64 `json:"budget"`
	OverBy     float64 `json:"overBy"`
	Percentage float64 `json:"percentage"`
	Note       string  `json:"note,omitempty"` // contextual note
}

type SpendingTrend struct {
	Direction   string  `json:"direction"`   // "up", "down", "stable"
	ChangePercent float64 `json:"changePercent"`
	Comparison  string  `json:"comparison"`
}

type Recommendation struct {
	Priority int    `json:"priority"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Impact   string `json:"impact"` // "high", "medium", "low"
	Category string `json:"category"` // "tax", "budget", "savings", "debt"
}

type Opportunity struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Timeline    string `json:"timeline"`
	Action      string `json:"action"`
}

func handleInsights(w http.ResponseWriter, r *http.Request) {
	month := time.Now().Format("2006-01")

	// Gather all required data
	income, _ := db.GetMonthlyIncome()
	if income == 0 {
		income = 6390
	}

	budgetSummary, _ := db.GetBudgetSummary(month)
	goalProgress, _ := db.GetGoalProgress()

	// Get savings - use actual transaction data where available
	// Pre-tax deductions (not in bank statements - must use config)
	contrib401k := getConfigFloat("savings_401k_per_check", 260) * 2
	contrib401kMatch := getConfigFloat("savings_401k_match_per_check", 260) * 2

	// Post-tax contributions - calculate from actual transactions this month
	contribBetterment := getMonthlyContributions(month, "betterment")
	contribRobinhood := getMonthlyContributions(month, "robinhood")
	contribSoFiSavings := getMonthlyContributions(month, "sofi_savings")

	employeeSavings := contrib401k + contribBetterment + contribRobinhood + contribSoFiSavings
	totalSavingsWithMatch := employeeSavings + contrib401kMatch

	// Get car loan info
	var carLoanBalance float64
	db.DB.QueryRow(`SELECT CAST(value AS REAL) FROM config WHERE key = 'car_loan_balance'`).Scan(&carLoanBalance)
	carPayment := getConfigFloat("car_payment", 503)

	// Calculate health score components
	components := calculateHealthComponents(income, totalSavingsWithMatch, budgetSummary, goalProgress)
	healthScore := calculateHealthScore(components)

	// Goal assessments
	goalAssessments := assessGoals(goalProgress)

	// Budget warnings
	budgetWarnings := findBudgetWarnings(budgetSummary)

	// Spending trend
	spendingTrend := calculateSpendingTrend()

	// Recommendations
	recommendations := generateRecommendations(income, budgetSummary, goalProgress, carLoanBalance, carPayment)

	// Opportunities
	opportunities := findOpportunities(carLoanBalance, carPayment)

	resp := InsightsResponse{
		HealthScore:     healthScore,
		GoalAssessments: goalAssessments,
		BudgetWarnings:  budgetWarnings,
		SpendingTrend:   spendingTrend,
		Recommendations: recommendations,
		Opportunities:   opportunities,
	}

	writeJSON(w, resp)
}

func calculateHealthComponents(income, savings float64, budget []db.BudgetSummary, goals []db.GoalProgress) []ScoreComponent {
	var components []ScoreComponent

	// 1. Emergency Fund Status (25%)
	var efCurrent, efTarget float64
	for _, g := range goals {
		if strings.Contains(strings.ToLower(g.Name), "emergency") {
			efCurrent = g.CurrentAmount
			efTarget = g.TargetAmount
			break
		}
	}
	efScore := 10.0
	efDetail := "Fully funded"
	if efTarget > 0 {
		efPct := (efCurrent / efTarget) * 100
		efScore = (efPct / 100) * 10
		if efScore > 10 {
			efScore = 10
		}
		if efPct >= 100 {
			efDetail = "Fully funded"
		} else {
			efDetail = fmt.Sprintf("%.0f%% funded", efPct)
		}
	}
	components = append(components, ScoreComponent{
		Name:   "Emergency Fund",
		Score:  efScore,
		Weight: 0.25,
		Detail: efDetail,
	})

	// 2. Savings Rate (25%)
	savingsRate := 0.0
	if income > 0 {
		savingsRate = (savings / income) * 100
	}
	srScore := (savingsRate / 30) * 10 // 30% = 10
	if srScore > 10 {
		srScore = 10
	}
	components = append(components, ScoreComponent{
		Name:   "Savings Rate",
		Score:  srScore,
		Weight: 0.25,
		Detail: fmt.Sprintf("%.1f%% of income", savingsRate),
	})

	// 3. Budget Adherence (25%)
	overBudgetCount := 0
	totalCategories := 0
	for _, b := range budget {
		if b.Planned > 0 {
			totalCategories++
			if b.Actual > b.Planned {
				overBudgetCount++
			}
		}
	}
	baScore := 10.0
	if totalCategories > 0 {
		adherenceRate := float64(totalCategories-overBudgetCount) / float64(totalCategories)
		baScore = adherenceRate * 10
	}
	components = append(components, ScoreComponent{
		Name:   "Budget Adherence",
		Score:  baScore,
		Weight: 0.25,
		Detail: fmt.Sprintf("%d of %d categories on track", totalCategories-overBudgetCount, totalCategories),
	})

	// 4. Goal Progress (25%)
	// Exclude 401k from average - user intentionally contributes to match only
	// Include excess emergency fund toward House/Travel goals
	var totalGoalProgress float64
	activeGoals := 0
	for _, g := range goals {
		if g.TargetAmount > 0 {
			// Skip 401k - user contributes to match only, not trying to max
			if strings.Contains(strings.ToLower(g.Name), "401k") {
				continue
			}
			// Skip "Pay Off Car" - 0% interest, minimum payments are intentional
			if strings.Contains(strings.ToLower(g.Name), "car") && strings.Contains(strings.ToLower(g.Name), "pay") {
				continue
			}
			activeGoals++
			pct := g.PercentComplete
			// For House/Travel, add emergency fund excess
			nameLower := strings.ToLower(g.Name)
			if strings.Contains(nameLower, "house") || strings.Contains(nameLower, "travel fund") {
				excessEF := efCurrent - efTarget
				if excessEF > 0 {
					effectiveCurrent := g.CurrentAmount + excessEF
					pct = (effectiveCurrent / g.TargetAmount) * 100
				}
			}
			if pct > 100 {
				pct = 100
			}
			totalGoalProgress += pct
		}
	}
	gpScore := 0.0
	if activeGoals > 0 {
		avgProgress := totalGoalProgress / float64(activeGoals)
		gpScore = avgProgress / 10
	}
	components = append(components, ScoreComponent{
		Name:   "Goal Progress",
		Score:  gpScore,
		Weight: 0.25,
		Detail: fmt.Sprintf("%.0f%% avg across %d goals", totalGoalProgress/float64(max(activeGoals, 1)), activeGoals),
	})

	return components
}

func calculateHealthScore(components []ScoreComponent) HealthScore {
	var weightedSum, totalWeight float64
	for _, c := range components {
		weightedSum += c.Score * c.Weight
		totalWeight += c.Weight
	}

	score := 0.0
	if totalWeight > 0 {
		score = weightedSum / totalWeight
	}

	grade := "F"
	if score >= 9 {
		grade = "A+"
	} else if score >= 8.5 {
		grade = "A"
	} else if score >= 8 {
		grade = "A-"
	} else if score >= 7.5 {
		grade = "B+"
	} else if score >= 7 {
		grade = "B"
	} else if score >= 6.5 {
		grade = "B-"
	} else if score >= 6 {
		grade = "C+"
	} else if score >= 5.5 {
		grade = "C"
	} else if score >= 5 {
		grade = "C-"
	} else if score >= 4 {
		grade = "D"
	}

	return HealthScore{
		Score:      score,
		Grade:      grade,
		Components: components,
	}
}

func assessGoals(goals []db.GoalProgress) []GoalAssessment {
	var assessments []GoalAssessment

	// Find emergency fund excess (shares SoFi account with House/Travel)
	var efExcess float64
	for _, g := range goals {
		if strings.Contains(strings.ToLower(g.Name), "emergency") {
			if g.CurrentAmount > g.TargetAmount {
				efExcess = g.CurrentAmount - g.TargetAmount
			}
			break
		}
	}

	for _, g := range goals {
		status := "not-started"
		advice := ""
		monthsToGoal := 0
		estCompletion := ""
		effectivePercent := g.PercentComplete

		nameLower := strings.ToLower(g.Name)

		// Skip 401k from "needs attention" - user contributes to match only
		is401k := strings.Contains(nameLower, "401k")
		// Skip car payoff - 0% interest, minimum payments are intentional
		isCarPayoff := strings.Contains(nameLower, "car") && (strings.Contains(nameLower, "pay") || strings.Contains(nameLower, "off"))

		// House Down Payment and Travel Fund share SoFi with Emergency Fund
		// Excess emergency fund counts toward these goals
		isLinkedToEF := strings.Contains(nameLower, "house") || strings.Contains(nameLower, "travel fund")
		if isLinkedToEF && efExcess > 0 && g.TargetAmount > 0 {
			effectiveCurrent := g.CurrentAmount + efExcess
			effectivePercent = (effectiveCurrent / g.TargetAmount) * 100
		}

		if effectivePercent >= 100 {
			status = "complete"
			advice = "Goal achieved! Consider setting a new target."
		} else if effectivePercent > 0 || isLinkedToEF {
			// Estimate based on typical contribution rates
			remaining := g.TargetAmount - g.CurrentAmount
			if isLinkedToEF {
				remaining = g.TargetAmount - (g.CurrentAmount + efExcess)
				if remaining < 0 {
					remaining = 0
				}
			}
			monthlyRate := g.CurrentAmount / 6 // Assume 6 months of history
			if isLinkedToEF && monthlyRate == 0 {
				monthlyRate = 200 // Assume $200/mo from excess EF contributions
			}
			if monthlyRate > 0 && remaining > 0 {
				monthsToGoal = int(remaining / monthlyRate)
				est := time.Now().AddDate(0, monthsToGoal, 0)
				estCompletion = est.Format("Jan 2006")
			}

			if effectivePercent >= 80 {
				status = "on-track"
				advice = "Almost there! Stay the course."
			} else if effectivePercent >= 50 {
				status = "on-track"
				advice = "Good progress. Keep contributing consistently."
			} else if is401k {
				// 401k at match level is intentional - don't flag as needs attention
				status = "on-track"
				advice = "Contributing to employer match. Other priorities first."
			} else if isCarPayoff {
				// Car loan at 0% - minimum payments are intentional
				status = "on-track"
				advice = "0% interest loan - minimum payments, invest the difference."
			} else if isLinkedToEF {
				status = "on-track"
				advice = fmt.Sprintf("Funded by excess emergency fund ($%.0f available).", efExcess)
			} else {
				status = "needs-attention"
				advice = "Consider increasing contributions to stay on track."
			}
		} else {
			if isLinkedToEF {
				status = "on-track"
				advice = fmt.Sprintf("Will be funded by excess emergency fund ($%.0f available).", efExcess)
			} else {
				advice = "Not yet started. Consider allocating funds to this goal."
			}
		}

		assessments = append(assessments, GoalAssessment{
			Name:            g.Name,
			Status:          status,
			PercentComplete: effectivePercent,
			MonthsToGoal:    monthsToGoal,
			EstCompletion:   estCompletion,
			Advice:          advice,
		})
	}

	return assessments
}

func findBudgetWarnings(budget []db.BudgetSummary) []BudgetWarning {
	var warnings []BudgetWarning

	for _, b := range budget {
		if b.Planned > 0 && b.Actual > b.Planned {
			pct := (b.Actual / b.Planned) * 100
			severity := "warning"
			if pct >= 150 {
				severity = "critical"
			}

			note := ""
			// Add context for categories that commonly include miscategorized items
			if strings.ToLower(b.Category) == "groceries" {
				note = "May include Walmart purchases for gifts/household items"
			}

			warnings = append(warnings, BudgetWarning{
				Category:   b.Category,
				Severity:   severity,
				Spent:      b.Actual,
				Budget:     b.Planned,
				OverBy:     b.Actual - b.Planned,
				Percentage: pct,
				Note:       note,
			})
		}
	}

	// Sort by percentage descending (worst first)
	sort.Slice(warnings, func(i, j int) bool {
		return warnings[i].Percentage > warnings[j].Percentage
	})

	return warnings
}

func calculateSpendingTrend() SpendingTrend {
	// Get last 6 months of spending
	rows, err := db.DB.Query(`
		SELECT strftime('%Y-%m', t.date) as month,
		       SUM(CASE
		           WHEN a.type = 'credit' AND t.amount > 0 THEN t.amount
		           WHEN a.type IN ('checking', 'savings') AND t.amount < 0 THEN ABS(t.amount)
		           ELSE 0
		       END) as spent
		FROM transactions t
		JOIN accounts a ON t.account_id = a.id
		JOIN categories c ON t.category_id = c.id
		WHERE c.name NOT IN ('CC Payment', 'Transfer', 'Income', 'Shared Expenses')
		GROUP BY month
		ORDER BY month DESC
		LIMIT 6
	`)
	if err != nil {
		return SpendingTrend{Direction: "stable", ChangePercent: 0, Comparison: "Unable to calculate trend"}
	}
	defer rows.Close()

	var months []float64
	for rows.Next() {
		var m string
		var spent float64
		rows.Scan(&m, &spent)
		months = append(months, spent)
	}

	if len(months) < 4 {
		return SpendingTrend{Direction: "stable", ChangePercent: 0, Comparison: "Not enough data"}
	}

	// Compare recent 3 months avg vs previous 3 months
	recent := (months[0] + months[1] + months[2]) / 3
	previous := (months[3] + months[4] + months[5]) / 3

	changePct := 0.0
	if previous > 0 {
		changePct = ((recent - previous) / previous) * 100
	}

	direction := "stable"
	comparison := "Spending is stable compared to recent months"
	if changePct > 5 {
		direction = "up"
		comparison = fmt.Sprintf("Spending up %.0f%% vs prior 3-month average", changePct)
	} else if changePct < -5 {
		direction = "down"
		comparison = fmt.Sprintf("Spending down %.0f%% vs prior 3-month average", -changePct)
	}

	return SpendingTrend{
		Direction:     direction,
		ChangePercent: changePct,
		Comparison:    comparison,
	}
}

func generateRecommendations(income float64, budget []db.BudgetSummary, goals []db.GoalProgress, carLoan, carPayment float64) []Recommendation {
	var recs []Recommendation
	priority := 1

	// Check Roth IRA contribution limits (2026 limit: $7,000)
	rothPerCheck := getConfigFloat("savings_roth_ira_per_check", 290)
	rothAnnualProjection := rothPerCheck * 26 // 26 paychecks per year

	for _, g := range goals {
		if strings.Contains(strings.ToLower(g.Name), "roth") {
			remaining := g.TargetAmount - g.CurrentAmount

			// Check if close to maxing out current year
			if remaining > 0 && remaining <= 500 {
				recs = append(recs, Recommendation{
					Priority: priority,
					Title:    "Max out Roth IRA",
					Detail:   fmt.Sprintf("You're only $%.0f from maxing your Roth IRA. Consider a lump sum to hit the $7,000 limit before year end.", remaining),
					Impact:   "high",
					Category: "tax",
				})
				priority++
			}

			// Check if per-check allocation exceeds annual limit (for future planning)
			if rothAnnualProjection > 7000 && remaining > 0 {
				excess := rothAnnualProjection - 7000
				suggestedPerCheck := 7000.0 / 26
				recs = append(recs, Recommendation{
					Priority: priority,
					Title:    "Adjust Roth IRA contribution rate",
					Detail:   fmt.Sprintf("Your $%.0f/check allocation projects to $%.0f/year, exceeding the $7,000 limit by $%.0f. Consider reducing to $%.0f/check and redirecting $%.0f to HSA.", rothPerCheck, rothAnnualProjection, excess, suggestedPerCheck, rothPerCheck-suggestedPerCheck),
					Impact:   "medium",
					Category: "tax",
				})
				priority++
			}
			break
		}
	}

	// Check HSA contribution limits (2026 limit: $4,150 individual)
	for _, g := range goals {
		if strings.Contains(strings.ToLower(g.Name), "hsa") && strings.Contains(g.Name, "2026") {
			remaining := g.TargetAmount - g.CurrentAmount
			if remaining > 0 && remaining <= 500 {
				recs = append(recs, Recommendation{
					Priority: priority,
					Title:    "Max out HSA",
					Detail:   fmt.Sprintf("$%.0f remaining to max your HSA. HSA contributions are triple tax-advantaged.", remaining),
					Impact:   "high",
					Category: "tax",
				})
				priority++
			}
		}
	}

	// Check for critical budget overruns (skip Groceries - often includes miscategorized items)
	for _, b := range budget {
		if b.Planned > 0 && b.Actual > b.Planned*1.5 {
			// Skip Groceries - Walmart purchases often include gifts/household items
			if strings.ToLower(b.Category) == "groceries" {
				continue
			}
			recs = append(recs, Recommendation{
				Priority: priority,
				Title:    fmt.Sprintf("Address %s overspend", b.Category),
				Detail:   fmt.Sprintf("%s is %.0f%% over budget. Review transactions and consider adjusting habits or budget.", b.Category, (b.Actual/b.Planned)*100-100),
				Impact:   "medium",
				Category: "budget",
			})
			priority++
		}
	}

	// Check emergency fund status
	for _, g := range goals {
		if strings.Contains(strings.ToLower(g.Name), "emergency") {
			if g.PercentComplete >= 100 && g.CurrentAmount > g.TargetAmount*1.2 {
				excess := g.CurrentAmount - g.TargetAmount
				recs = append(recs, Recommendation{
					Priority: priority,
					Title:    "Reallocate excess emergency fund",
					Detail:   fmt.Sprintf("Emergency fund is %.0f%% funded with $%.0f excess. Consider moving excess to higher-yield investments.", g.PercentComplete, excess),
					Impact:   "low",
					Category: "savings",
				})
				priority++
			}
		}
	}

	// Note about car loan (0% interest - don't recommend accelerating)
	if carLoan > 0 {
		recs = append(recs, Recommendation{
			Priority: priority,
			Title:    "Continue minimum car payments",
			Detail:   "Your car loan is 0% interest. Keep making minimum payments and invest the difference instead of paying it off early.",
			Impact:   "medium",
			Category: "debt",
		})
		priority++
	}

	return recs
}

func findOpportunities(carLoan, carPayment float64) []Opportunity {
	var opps []Opportunity

	// Car payoff opportunity
	if carLoan > 0 && carPayment > 0 {
		monthsRemaining := int(carLoan / carPayment)
		payoffDate := time.Now().AddDate(0, monthsRemaining, 0)
		opps = append(opps, Opportunity{
			Title:       "Car Loan Payoff",
			Description: fmt.Sprintf("$%.0f/mo freed up when loan is paid off", carPayment),
			Timeline:    payoffDate.Format("January 2006"),
			Action:      fmt.Sprintf("In ~%d months, redirect $%.0f/mo to investments or goals", monthsRemaining, carPayment),
		})
	}

	// New year contribution room
	currentMonth := time.Now().Month()
	currentYear := time.Now().Year()
	if currentMonth >= 10 { // October onwards
		nextYear := currentYear + 1
		opps = append(opps, Opportunity{
			Title:       fmt.Sprintf("%d Contribution Room", nextYear),
			Description: "New tax-advantaged contribution limits reset",
			Timeline:    fmt.Sprintf("January %d", nextYear),
			Action:      fmt.Sprintf("Plan %d contributions: Roth IRA ($7,000), HSA ($4,150), 401k (continue 6%% match)", nextYear),
		})
	}

	return opps
}
