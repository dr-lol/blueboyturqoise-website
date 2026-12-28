package main

import (
	"fmt"

	"github.com/dr-lol/finance-report/internal/db"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	db.Init()
	defer db.Close()

	updates := map[string]float64{
		"Shopping":       600, // was 400
		"Dining Out":     500, // was 400
		"Groceries":      750, // was 600
		"Transportation": 350, // was 300
		"Subscriptions":  100, // was 75
		"Travel":         300, // was 0
	}

	fmt.Println("\n📝 Updating Budget Targets")
	fmt.Println("════════════════════════════════════════")

	for name, budget := range updates {
		var oldBudget float64
		db.DB.QueryRow("SELECT monthly_budget FROM categories WHERE name = ?", name).Scan(&oldBudget)

		_, err := db.DB.Exec("UPDATE categories SET monthly_budget = ? WHERE name = ?", budget, name)
		if err != nil {
			fmt.Printf("  ❌ %s: %v\n", name, err)
		} else {
			fmt.Printf("  ✅ %-18s $%.0f → $%.0f\n", name, oldBudget, budget)
		}
	}

	// Verify new totals
	var needs, wants, savings float64
	db.DB.QueryRow("SELECT SUM(monthly_budget) FROM categories WHERE type = 'needs'").Scan(&needs)
	db.DB.QueryRow("SELECT SUM(monthly_budget) FROM categories WHERE type = 'wants'").Scan(&wants)
	db.DB.QueryRow("SELECT SUM(monthly_budget) FROM categories WHERE type = 'savings'").Scan(&savings)

	income := 6390.0
	total := needs + wants + savings
	remaining := income - total

	fmt.Println("\n════════════════════════════════════════")
	fmt.Println("💵 NEW ALLOCATION")
	fmt.Println("════════════════════════════════════════")
	fmt.Printf("  Income:        $%.0f\n", income)
	fmt.Printf("  Needs:         $%.0f (%.1f%%)\n", needs, needs/income*100)
	fmt.Printf("  Wants:         $%.0f (%.1f%%)\n", wants, wants/income*100)
	fmt.Printf("  Savings:       $%.0f (%.1f%%)\n", savings, savings/income*100)
	fmt.Printf("  ─────────────────────────────\n")
	fmt.Printf("  Total Budget:  $%.0f (%.1f%%)\n", total, total/income*100)
	fmt.Printf("  Unallocated:   $%.0f (%.1f%%)\n", remaining, remaining/income*100)

	fmt.Println("\n🎯 DOWN PAYMENT FUND")
	fmt.Printf("  Available:     $%.0f/month\n", remaining)
	fmt.Printf("  Annual:        $%.0f/year\n", remaining*12)
	fmt.Printf("  Time to $25k:  %.1f years\n", 25000/(remaining*12))
	fmt.Println()
}
