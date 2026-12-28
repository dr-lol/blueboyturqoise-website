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

	accounts := []struct {
		name        string
		acctType    string
		institution string
	}{
		{"SoFi Checking", "checking", "sofi"},
		{"Chase Savings", "savings", "chase"},
		{"Robinhood Crypto", "brokerage", "robinhood"},
	}

	fmt.Println("\n📝 Creating Local Accounts")
	fmt.Println("════════════════════════════════════════")

	for _, a := range accounts {
		result, err := db.DB.Exec(
			"INSERT INTO accounts (name, type, institution, balance, plaid_enabled) VALUES (?, ?, ?, 0, 1)",
			a.name, a.acctType, a.institution)
		if err != nil {
			fmt.Printf("  ❌ %s: %v\n", a.name, err)
		} else {
			id, _ := result.LastInsertId()
			fmt.Printf("  ✅ %s (ID: %d)\n", a.name, id)
		}
	}
	fmt.Println()
}
