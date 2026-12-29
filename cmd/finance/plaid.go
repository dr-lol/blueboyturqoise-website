package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dr-lol/finance-report/internal/alerts"
	"github.com/dr-lol/finance-report/internal/db"
	"github.com/dr-lol/finance-report/internal/plaid"
	"github.com/spf13/cobra"
)

var plaidCmd = &cobra.Command{
	Use:   "plaid",
	Short: "Manage Plaid bank connections",
	Long: `Connect to banks via Plaid and sync transactions.

Commands:
  link     Connect a new bank account via Plaid Link
  sync     Download new transactions from connected banks
  status   Show connected banks and sync status
  map      Map Plaid accounts to local accounts
  unlink   Remove a connected bank`,
}

var plaidLinkCmd = &cobra.Command{
	Use:   "link",
	Short: "Connect a new bank account via Plaid Link",
	Long: `Opens a browser window to securely connect your bank account using Plaid.

Required environment variables:
  PLAID_CLIENT_ID      - Your Plaid client ID
  PLAID_SECRET         - Your Plaid secret key
  PLAID_ENV            - Environment: sandbox, development, or production
  PLAID_ENCRYPTION_KEY - 32-byte base64 key for encrypting access tokens

Generate an encryption key with: openssl rand -base64 32`,
	Run: func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		// Check for encryption key, offer to generate one
		if os.Getenv("PLAID_ENCRYPTION_KEY") == "" {
			key, err := plaid.GenerateEncryptionKey()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error generating key: %v\n", err)
				return
			}
			fmt.Println("No PLAID_ENCRYPTION_KEY found. Add this to your .env file:")
			fmt.Printf("\nPLAID_ENCRYPTION_KEY=%s\n\n", key)
			fmt.Println("Then run this command again.")
			return
		}

		client, err := plaid.NewClient()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("Starting Plaid Link (environment: %s)...\n", client.GetEnvironment())
		fmt.Println()

		result, err := client.StartLinkFlow(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("\n✅ Successfully linked %s!\n", result.InstitutionName)
		fmt.Println(strings.Repeat("─", 50))

		// Encrypt and save the access token
		encryptedToken, err := client.EncryptAccessToken(result.AccessToken)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error encrypting token: %v\n", err)
			return
		}

		// Save to database
		item := &db.PlaidItem{
			ItemID:               result.ItemID,
			AccessTokenEncrypted: encryptedToken,
			InstitutionID:        &result.InstitutionID,
			InstitutionName:      &result.InstitutionName,
			Status:               "active",
		}

		if err := db.SavePlaidItem(item); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving to database: %v\n", err)
			return
		}

		// Save account links
		fmt.Printf("\nLinked accounts:\n")
		for _, acct := range result.Accounts {
			link := &db.PlaidAccountLink{
				PlaidItemID:    item.ID,
				PlaidAccountID: acct.AccountID,
				AccountName:    &acct.Name,
				AccountType:    &acct.Type,
				AccountSubtype: &acct.Subtype,
				Mask:           &acct.Mask,
				IsActive:       true,
			}
			if err := db.SavePlaidAccountLink(link); err != nil {
				fmt.Fprintf(os.Stderr, "  Error saving account: %v\n", err)
				continue
			}
			fmt.Printf("  • %s (%s) ****%s\n", acct.Name, acct.Subtype, acct.Mask)
		}

		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Println("  1. Run 'finance plaid map' to link Plaid accounts to local accounts")
		fmt.Println("  2. Run 'finance plaid sync' to download transactions")
		fmt.Println()
	},
}

var plaidSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Download new transactions from connected banks",
	Long:  "Syncs transactions from all connected Plaid accounts.",
	Run: func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		client, err := plaid.NewClient()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		items, err := db.GetPlaidItems()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(items) == 0 {
			fmt.Println("No linked banks. Run 'finance plaid link' to connect a bank.")
			return
		}

		fmt.Println("🔄 Syncing transactions...")
		fmt.Println(strings.Repeat("─", 50))

		syncer := plaid.NewTransactionSync(client)
		mapper := plaid.NewCategoryMapping(db.DB)

		totalAdded := 0
		totalModified := 0
		totalRemoved := 0

		for _, item := range items {
			name := "Unknown"
			if item.InstitutionName != nil {
				name = *item.InstitutionName
			}

			if item.Status != "active" {
				fmt.Printf("\n⚠️  %s: %s\n", name, item.Status)
				continue
			}

			fmt.Printf("\n📦 %s\n", name)

			// Decrypt access token
			accessToken, err := client.DecryptAccessToken(item.AccessTokenEncrypted)
			if err != nil {
				fmt.Printf("   ❌ Error decrypting token: %v\n", err)
				continue
			}

			// Get account links for this item
			links, err := db.GetPlaidAccountLinks(item.ID)
			if err != nil {
				fmt.Printf("   ❌ Error getting accounts: %v\n", err)
				continue
			}

			// Build mapping from Plaid account ID to local account ID
			accountMap := make(map[string]int64)
			for _, link := range links {
				if link.LocalAccountID != nil && link.IsActive {
					accountMap[link.PlaidAccountID] = *link.LocalAccountID
				}
			}

			if len(accountMap) == 0 {
				fmt.Println("   ⚠️  No accounts mapped. Run 'finance plaid map'")
				continue
			}

			// Sync transactions
			added, modified, removed, cursor, err := syncer.SyncAllTransactions(ctx, accessToken, item.SyncCursor)
			if err != nil {
				fmt.Printf("   ❌ Error syncing: %v\n", err)
				db.UpdatePlaidItemStatus(item.ID, "error", nil, strPtr(err.Error()))
				continue
			}

			// Process added transactions
			addedCount := 0
			for _, tx := range added {
				localAccountID, ok := accountMap[tx.AccountID]
				if !ok {
					continue // Account not mapped
				}

				lt := mapper.MapTransaction(tx, localAccountID)
				err := db.InsertPlaidTransaction(
					lt.AccountID,
					lt.Date.Format("2006-01-02"),
					lt.Description,
					lt.Amount,
					lt.Merchant,
					lt.CategoryID,
					lt.PlaidID,
				)
				if err != nil {
					continue
				}
				addedCount++
			}

			// Process modified transactions
			modifiedCount := 0
			for _, tx := range modified {
				localAccountID, ok := accountMap[tx.AccountID]
				if !ok {
					continue
				}

				lt := mapper.MapTransaction(tx, localAccountID)
				err := db.UpdatePlaidTransaction(
					lt.PlaidID,
					lt.Date.Format("2006-01-02"),
					lt.Description,
					lt.Amount,
					lt.Merchant,
					lt.CategoryID,
				)
				if err == nil {
					modifiedCount++
				}
			}

			// Process removed transactions
			removedCount := 0
			for _, txID := range removed {
				if err := db.DeletePlaidTransaction(txID); err == nil {
					removedCount++
				}
			}

			// Update balances
			balances, err := syncer.GetAccountBalances(ctx, accessToken)
			if err == nil {
				for plaidAcctID, bal := range balances {
					db.UpdatePlaidAccountBalance(plaidAcctID, bal.Current, bal.Available)
					if localID, ok := accountMap[plaidAcctID]; ok {
						// For credit cards, Plaid reports positive balance as amount owed
						// Our system uses negative for credit card debt
						link, _ := db.GetPlaidAccountLinkByPlaidID(plaidAcctID)
						if link != nil && link.AccountType != nil && *link.AccountType == "credit" {
							db.UpdateAccountBalance(localID, -bal.Current)
						} else {
							db.UpdateAccountBalance(localID, bal.Current)
						}
					}
				}
			}

			// Sync investment holdings (for brokerage/investment accounts)
			holdings, err := syncer.GetInvestmentHoldings(ctx, accessToken)
			if err != nil {
				// Expected errors for non-investment accounts or items without investments consent
				errStr := err.Error()
				if !strings.Contains(errStr, "PRODUCTS_NOT_READY") &&
					!strings.Contains(errStr, "NO_INVESTMENT_ACCOUNTS") &&
					!strings.Contains(errStr, "PRODUCT_NOT_ENABLED") &&
					!strings.Contains(errStr, "ADDITIONAL_CONSENT_REQUIRED") &&
					!strings.Contains(errStr, "NO_INVESTMENT_AUTH_ACCOUNTS") {
					fmt.Printf("   ⚠️  Holdings error: %v\n", err)
				}
			} else if len(holdings) > 0 {
				holdingsCount := 0
				for _, h := range holdings {
					localID, ok := accountMap[h.AccountID]
					if !ok {
						continue
					}
					err := db.UpsertPlaidHolding(
						localID,
						h.Symbol,
						h.Name,
						h.Quantity,
						h.InstitutionPrice,
						h.InstitutionValue,
						h.CostBasis,
						h.AssetClass,
						h.SecurityID,
						h.InstitutionPriceAsOf,
					)
					if err == nil {
						holdingsCount++
					}
				}
				if holdingsCount > 0 {
					fmt.Printf("   📈 Holdings updated: %d\n", holdingsCount)
				}
			}

			// Update sync cursor
			db.UpdateSyncCursor(item.ID, cursor)

			fmt.Printf("   ✅ Added: %d, Modified: %d, Removed: %d\n", addedCount, modifiedCount, removedCount)
			totalAdded += addedCount
			totalModified += modifiedCount
			totalRemoved += removedCount
		}

		fmt.Println(strings.Repeat("─", 50))
		fmt.Printf("Total: Added %d, Modified %d, Removed %d\n\n", totalAdded, totalModified, totalRemoved)

		// Check budget thresholds and send alerts
		if alertsSent, err := alerts.CheckBudgetAlerts(); err != nil {
			fmt.Printf("Warning: failed to check budget alerts: %v\n", err)
		} else if alertsSent > 0 {
			fmt.Printf("📢 Sent %d budget alert(s) to Discord\n\n", alertsSent)
		}

		// Check transaction-related alerts (large transactions, low balance, bills, savings, milestones)
		sinceDate := time.Now().AddDate(0, 0, -7) // Check last 7 days of transactions
		if alertsSent, err := alerts.CheckAllTransactionAlerts(sinceDate); err != nil {
			fmt.Printf("Warning: failed to check transaction alerts: %v\n", err)
		} else if alertsSent > 0 {
			fmt.Printf("📢 Sent %d additional alert(s) to Discord\n\n", alertsSent)
		}
	},
}

var plaidStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show connected banks and sync status",
	Run: func(cmd *cobra.Command, args []string) {
		items, err := db.GetPlaidItems()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(items) == 0 {
			fmt.Println("\n🏦 No banks connected.")
			fmt.Println("Run 'finance plaid link' to connect a bank.\n")
			return
		}

		fmt.Println("\n🏦 Connected Banks")
		fmt.Println(strings.Repeat("─", 60))

		for _, item := range items {
			name := "Unknown"
			if item.InstitutionName != nil {
				name = *item.InstitutionName
			}

			statusIcon := "✅"
			switch item.Status {
			case "error":
				statusIcon = "❌"
			case "pending_reauth":
				statusIcon = "🔑"
			case "revoked":
				statusIcon = "🚫"
			}

			fmt.Printf("\n%s %s (ID: %d)\n", statusIcon, name, item.ID)
			fmt.Printf("   Status: %s\n", item.Status)

			if item.LastSynced != nil {
				fmt.Printf("   Last synced: %s\n", item.LastSynced.Format("2006-01-02 15:04"))
			} else {
				fmt.Println("   Last synced: Never")
			}

			if item.ErrorMessage != nil {
				fmt.Printf("   Error: %s\n", *item.ErrorMessage)
			}

			// Get accounts
			links, err := db.GetPlaidAccountLinks(item.ID)
			if err == nil && len(links) > 0 {
				fmt.Println("   Accounts:")
				for _, link := range links {
					name := "Unknown"
					if link.AccountName != nil {
						name = *link.AccountName
					}
					mask := ""
					if link.Mask != nil {
						mask = "****" + *link.Mask
					}

					mapped := "❌ Not mapped"
					if link.LocalAccountID != nil {
						mapped = fmt.Sprintf("→ Local ID %d", *link.LocalAccountID)
					}

					activeIcon := ""
					if !link.IsActive {
						activeIcon = " (inactive)"
					}

					fmt.Printf("     • %s %s %s%s\n", name, mask, mapped, activeIcon)
				}
			}
		}

		fmt.Println()
	},
}

var plaidMapCmd = &cobra.Command{
	Use:   "map",
	Short: "Map Plaid accounts to local accounts",
	Long:  "Link Plaid accounts to existing local accounts for transaction sync.",
	Run: func(cmd *cobra.Command, args []string) {
		links, err := db.GetAllPlaidAccountLinks()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(links) == 0 {
			fmt.Println("No Plaid accounts found. Run 'finance plaid link' first.")
			return
		}

		accounts, err := db.GetAccounts()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Println("\n🔗 Plaid Account Mappings")
		fmt.Println(strings.Repeat("─", 70))

		fmt.Printf("\n%-4s %-25s %-12s %-25s\n", "ID", "Plaid Account", "Mask", "Local Account")
		fmt.Println(strings.Repeat("─", 70))

		for _, link := range links {
			name := "Unknown"
			if link.AccountName != nil {
				name = *link.AccountName
			}
			if len(name) > 25 {
				name = name[:22] + "..."
			}

			mask := ""
			if link.Mask != nil {
				mask = "****" + *link.Mask
			}

			localName := "❌ Not mapped"
			if link.LocalAccountName != nil {
				localName = "✅ " + *link.LocalAccountName
			}

			fmt.Printf("%-4d %-25s %-12s %-25s\n", link.ID, name, mask, localName)
		}

		fmt.Println()
		fmt.Println("Local accounts available:")
		for _, a := range accounts {
			fmt.Printf("  [%d] %s (%s)\n", a.ID, a.Name, a.Type)
		}

		fmt.Println("\nTo map: finance plaid map set <plaid_link_id> <local_account_id>")
		fmt.Println()
	},
}

var plaidMapSetCmd = &cobra.Command{
	Use:   "set <plaid_link_id> <local_account_id>",
	Short: "Map a Plaid account to a local account",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		linkID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid Plaid link ID: %s\n", args[0])
			return
		}

		localID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid local account ID: %s\n", args[1])
			return
		}

		if err := db.UpdatePlaidAccountLinkMapping(linkID, localID); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("✅ Mapped Plaid link %d to local account %d\n", linkID, localID)
	},
}

var plaidUnlinkCmd = &cobra.Command{
	Use:   "unlink <item_id>",
	Short: "Remove a connected bank",
	Long:  "Removes a Plaid connection. Existing transactions will remain.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		itemID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid item ID: %s\n", args[0])
			return
		}

		item, err := db.GetPlaidItemByID(itemID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		name := "Unknown"
		if item.InstitutionName != nil {
			name = *item.InstitutionName
		}

		// Try to revoke access token with Plaid
		client, err := plaid.NewClient()
		if err == nil {
			accessToken, err := client.DecryptAccessToken(item.AccessTokenEncrypted)
			if err == nil {
				ctx := context.Background()
				client.RemoveItem(ctx, accessToken)
			}
		}

		// Delete from database
		if err := db.DeletePlaidItem(itemID); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("✅ Unlinked %s\n", name)
		fmt.Println("Note: Existing transactions have been preserved.")
	},
}

func strPtr(s string) *string {
	return &s
}

var plaidEnableInvestmentsCmd = &cobra.Command{
	Use:   "enable-investments <item_id>",
	Short: "Enable investments product on an existing bank connection",
	Long: `Opens Plaid Link in update mode to add investments access to an existing connection.

Use 'finance plaid status' to find the item ID.

Example:
  finance plaid enable-investments 4   # Enable investments for Robinhood (ID 4)`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		itemID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid item ID: %s\n", args[0])
			return
		}

		item, err := db.GetPlaidItemByID(itemID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		name := "Unknown"
		if item.InstitutionName != nil {
			name = *item.InstitutionName
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		client, err := plaid.NewClient()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		// Decrypt access token
		accessToken, err := client.DecryptAccessToken(item.AccessTokenEncrypted)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error decrypting token: %v\n", err)
			return
		}

		fmt.Printf("Enabling investments product for %s...\n", name)
		fmt.Println()

		result, err := client.StartUpdateLinkFlow(ctx, accessToken, []string{"investments"})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		fmt.Printf("\n✅ Successfully updated %s!\n", name)
		fmt.Println(strings.Repeat("─", 50))

		// Update accounts if needed
		if len(result.Accounts) > 0 {
			fmt.Printf("Accounts found: %d\n", len(result.Accounts))
			for _, acct := range result.Accounts {
				fmt.Printf("  • %s (%s) ****%s\n", acct.Name, acct.Subtype, acct.Mask)
			}
		}

		fmt.Println("\nRun 'finance plaid sync' to fetch investment holdings.")
	},
}

func init() {
	plaidCmd.AddCommand(plaidLinkCmd)
	plaidCmd.AddCommand(plaidSyncCmd)
	plaidCmd.AddCommand(plaidStatusCmd)
	plaidCmd.AddCommand(plaidMapCmd)
	plaidCmd.AddCommand(plaidUnlinkCmd)
	plaidCmd.AddCommand(plaidEnableInvestmentsCmd)

	plaidMapCmd.AddCommand(plaidMapSetCmd)

	rootCmd.AddCommand(plaidCmd)
}
