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

	// Get current budgets by type
	rows, _ := db.DB.Query(`
		SELECT type, SUM(monthly_budget)
		FROM categories
		GROUP BY type
	`)
	current := make(map[string]float64)
	for rows.Next() {
		var t string
		var sum float64
		rows.Scan(&t, &sum)
		current[t] = sum
	}
	rows.Close()

	// Get individual category budgets
	rows2, _ := db.DB.Query(`SELECT name, type, monthly_budget FROM categories ORDER BY type, name`)
	fmt.Println("\n📋 Current Budget Breakdown")
	fmt.Println("════════════════════════════════════════════════════════════")
	for rows2.Next() {
		var name, t string
		var budget float64
		rows2.Scan(&name, &t, &budget)
		if budget > 0 {
			fmt.Printf("  %-20s (%s): $%.0f\n", name, t, budget)
		}
	}
	rows2.Close()

	income := 6390.0

	fmt.Println("\n════════════════════════════════════════════════════════════")
	fmt.Println("💰 CURRENT BUDGET ALLOCATION")
	fmt.Println("════════════════════════════════════════════════════════════")
	fmt.Printf("  Income:        $%.0f\n", income)
	fmt.Printf("  Needs:         $%.0f (%.1f%%)\n", current["needs"], current["needs"]/income*100)
	fmt.Printf("  Wants:         $%.0f (%.1f%%)\n", current["wants"], current["wants"]/income*100)
	fmt.Printf("  Savings:       $%.0f (%.1f%%)\n", current["savings"], current["savings"]/income*100)
	total := current["needs"] + current["wants"] + current["savings"]
	fmt.Printf("  ─────────────────────────────\n")
	fmt.Printf("  Total Budget:  $%.0f (%.1f%%)\n", total, total/income*100)
	fmt.Printf("  Unallocated:   $%.0f (%.1f%%)\n", income-total, (income-total)/income*100)

	// Proposed changes
	proposed := map[string]float64{
		"Shopping":       700,  // was 400, avg 1385 - cut back
		"Dining Out":     550,  // was 400, avg 619
		"Groceries":      750,  // was 600, avg 713
		"Transportation": 350,  // was 300, avg 314
		"Subscriptions":  100,  // was 75, avg 84
		"Travel":         400,  // was 0, avg 462
	}

	currentVals := map[string]float64{
		"Shopping":       400,
		"Dining Out":     400,
		"Groceries":      600,
		"Transportation": 300,
		"Subscriptions":  75,
		"Travel":         0,
	}

	deltaNeeds := (proposed["Groceries"] - currentVals["Groceries"]) +
		(proposed["Transportation"] - currentVals["Transportation"])
	deltaWants := (proposed["Shopping"] - currentVals["Shopping"]) +
		(proposed["Dining Out"] - currentVals["Dining Out"]) +
		(proposed["Subscriptions"] - currentVals["Subscriptions"]) +
		(proposed["Travel"] - currentVals["Travel"])

	newNeeds := current["needs"] + deltaNeeds
	newWants := current["wants"] + deltaWants
	newSavings := current["savings"]
	newTotal := newNeeds + newWants + newSavings

	fmt.Println("\n════════════════════════════════════════════════════════════")
	fmt.Println("📊 PROPOSED BUDGET CHANGES")
	fmt.Println("════════════════════════════════════════════════════════════")
	for name, val := range proposed {
		old := currentVals[name]
		diff := val - old
		sign := "+"
		if diff < 0 {
			sign = ""
		}
		fmt.Printf("  %-18s $%.0f → $%.0f (%s$%.0f)\n", name, old, val, sign, diff)
	}

	fmt.Println("\n════════════════════════════════════════════════════════════")
	fmt.Println("💵 PROPOSED ALLOCATION")
	fmt.Println("════════════════════════════════════════════════════════════")
	fmt.Printf("  Income:        $%.0f\n", income)
	fmt.Printf("  Needs:         $%.0f (%.1f%%) [was %.1f%%]\n", newNeeds, newNeeds/income*100, current["needs"]/income*100)
	fmt.Printf("  Wants:         $%.0f (%.1f%%) [was %.1f%%]\n", newWants, newWants/income*100, current["wants"]/income*100)
	fmt.Printf("  Savings:       $%.0f (%.1f%%)\n", newSavings, newSavings/income*100)
	fmt.Printf("  ─────────────────────────────\n")
	fmt.Printf("  Total Budget:  $%.0f (%.1f%%)\n", newTotal, newTotal/income*100)
	remaining := income - newTotal
	fmt.Printf("  Unallocated:   $%.0f (%.1f%%)\n", remaining, remaining/income*100)

	fmt.Println("\n════════════════════════════════════════════════════════════")
	fmt.Println("🎯 ROOM FOR ADDITIONAL GOALS")
	fmt.Println("════════════════════════════════════════════════════════════")
	fmt.Printf("  Available after proposed budget: $%.0f/month\n", remaining)
	fmt.Println()
	fmt.Println("  Option A - Aggressive savings:")
	fmt.Printf("    • Down Payment Fund: $%.0f/mo → $%.0f/year\n", remaining, remaining*12)
	fmt.Println()
	fmt.Println("  Option B - Balanced:")
	downPayment := 300.0
	fmt.Printf("    • Down Payment Fund: $300/mo → $3,600/year\n")
	fmt.Printf("    • Extra cushion:     $%.0f/mo for unexpected expenses\n", remaining-downPayment)

	fmt.Println("\n════════════════════════════════════════════════════════════")
	fmt.Println("📐 50/30/20 RULE COMPARISON")
	fmt.Println("════════════════════════════════════════════════════════════")
	ideal50 := income * 0.50
	ideal30 := income * 0.30
	ideal20 := income * 0.20
	fmt.Printf("  Guideline:  50%% needs ($%.0f) / 30%% wants ($%.0f) / 20%% savings ($%.0f)\n",
		ideal50, ideal30, ideal20)
	fmt.Printf("  Proposed:   %.0f%% needs ($%.0f) / %.0f%% wants ($%.0f) / %.0f%% savings ($%.0f)\n",
		newNeeds/income*100, newNeeds,
		newWants/income*100, newWants,
		newSavings/income*100, newSavings)
	fmt.Println()

	if newNeeds > ideal50 {
		fmt.Printf("  ⚠️  Needs %.0f%% over guideline (by $%.0f)\n", (newNeeds-ideal50)/income*100, newNeeds-ideal50)
	}
	if newWants > ideal30 {
		fmt.Printf("  ⚠️  Wants %.0f%% over guideline (by $%.0f)\n", (newWants-ideal30)/income*100, newWants-ideal30)
	}
	if newSavings < ideal20 {
		fmt.Printf("  ⚠️  Savings %.0f%% under guideline (by $%.0f)\n", (ideal20-newSavings)/income*100, ideal20-newSavings)
	}
	fmt.Println()
}
