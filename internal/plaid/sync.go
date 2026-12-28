package plaid

import (
	"context"
	"fmt"
	"time"

	"github.com/plaid/plaid-go/v29/plaid"
)

// TransactionSync holds sync state and results
type TransactionSync struct {
	client *Client
}

// NewTransactionSync creates a new transaction sync helper
func NewTransactionSync(client *Client) *TransactionSync {
	return &TransactionSync{client: client}
}

// PlaidTransaction represents a transaction from Plaid
type PlaidTransaction struct {
	TransactionID           string
	AccountID               string
	Amount                  float64
	Date                    time.Time
	Name                    string
	MerchantName            *string
	Category                string   // Primary category
	DetailedCategory        string   // Personal finance category
	Pending                 bool
	PaymentChannel          string   // online, in store, other
	TransactionType         string   // place, digital, special, unresolved
}

// SyncTransactions fetches transactions using the /transactions/sync endpoint
func (ts *TransactionSync) SyncTransactions(ctx context.Context, accessToken string, cursor *string) (added []PlaidTransaction, modified []PlaidTransaction, removed []string, nextCursor string, hasMore bool, err error) {
	req := plaid.NewTransactionsSyncRequest(accessToken)
	if cursor != nil && *cursor != "" {
		req.SetCursor(*cursor)
	}

	// Request 500 transactions per page
	req.SetCount(500)

	resp, _, err := ts.client.api.PlaidApi.TransactionsSync(ctx).TransactionsSyncRequest(*req).Execute()
	if err != nil {
		return nil, nil, nil, "", false, fmt.Errorf("transactions sync failed: %w", err)
	}

	// Convert added transactions
	for _, tx := range resp.GetAdded() {
		added = append(added, convertTransaction(tx))
	}

	// Convert modified transactions
	for _, tx := range resp.GetModified() {
		modified = append(modified, convertTransaction(tx))
	}

	// Get removed transaction IDs
	for _, tx := range resp.GetRemoved() {
		removed = append(removed, tx.GetTransactionId())
	}

	nextCursor = resp.GetNextCursor()
	hasMore = resp.GetHasMore()

	return added, modified, removed, nextCursor, hasMore, nil
}

// SyncAllTransactions syncs all available transactions, handling pagination
func (ts *TransactionSync) SyncAllTransactions(ctx context.Context, accessToken string, cursor *string) (added []PlaidTransaction, modified []PlaidTransaction, removed []string, finalCursor string, err error) {
	currentCursor := cursor

	for {
		a, m, r, nextCursor, hasMore, err := ts.SyncTransactions(ctx, accessToken, currentCursor)
		if err != nil {
			return added, modified, removed, finalCursor, err
		}

		added = append(added, a...)
		modified = append(modified, m...)
		removed = append(removed, r...)
		finalCursor = nextCursor

		if !hasMore {
			break
		}

		currentCursor = &nextCursor
	}

	return added, modified, removed, finalCursor, nil
}

// GetAccounts fetches current account balances
func (ts *TransactionSync) GetAccounts(ctx context.Context, accessToken string) ([]PlaidAccountInfo, error) {
	req := plaid.NewAccountsGetRequest(accessToken)
	resp, _, err := ts.client.api.PlaidApi.AccountsGet(ctx).AccountsGetRequest(*req).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts: %w", err)
	}

	var accounts []PlaidAccountInfo
	for _, acct := range resp.GetAccounts() {
		accounts = append(accounts, PlaidAccountInfo{
			AccountID: acct.GetAccountId(),
			Name:      acct.GetName(),
			Type:      string(acct.GetType()),
			Subtype:   string(acct.GetSubtype()),
			Mask:      acct.GetMask(),
		})
	}

	return accounts, nil
}

// GetAccountBalances fetches current account balances
func (ts *TransactionSync) GetAccountBalances(ctx context.Context, accessToken string) (map[string]AccountBalance, error) {
	req := plaid.NewAccountsBalanceGetRequest(accessToken)
	resp, _, err := ts.client.api.PlaidApi.AccountsBalanceGet(ctx).AccountsBalanceGetRequest(*req).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}

	balances := make(map[string]AccountBalance)
	for _, acct := range resp.GetAccounts() {
		bal := acct.GetBalances()
		balances[acct.GetAccountId()] = AccountBalance{
			Current:   bal.GetCurrent(),
			Available: bal.GetAvailable(),
			Limit:     bal.GetLimit(),
		}
	}

	return balances, nil
}

// AccountBalance holds balance info for an account
type AccountBalance struct {
	Current   float64
	Available float64
	Limit     float64
}

func convertTransaction(tx plaid.Transaction) PlaidTransaction {
	pt := PlaidTransaction{
		TransactionID:   tx.GetTransactionId(),
		AccountID:       tx.GetAccountId(),
		Amount:          tx.GetAmount(),
		Name:            tx.GetName(),
		Pending:         tx.GetPending(),
		PaymentChannel:  string(tx.GetPaymentChannel()),
		TransactionType: string(tx.GetTransactionType()),
	}

	// Parse date
	dateStr := tx.GetDate()
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		pt.Date = t
	}

	// Get merchant name if available
	if mn := tx.GetMerchantName(); mn != "" {
		pt.MerchantName = &mn
	}

	// Get categories
	if cats := tx.GetCategory(); len(cats) > 0 {
		pt.Category = cats[0]
	}

	// Get personal finance category if available
	if pfc, ok := tx.GetPersonalFinanceCategoryOk(); ok && pfc != nil {
		pt.DetailedCategory = pfc.GetDetailed()
	}

	return pt
}
