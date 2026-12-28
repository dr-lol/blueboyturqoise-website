package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", "data/finance.db")
	defer db.Close()

	db.Exec("UPDATE accounts SET balance = 12589.18 WHERE name = 'Robinhood'")
	fmt.Println("Updated Robinhood balance to $12,589.18")
}
