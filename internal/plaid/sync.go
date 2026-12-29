package plaid

import (
	"context"
	"fmt"
	"strings"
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

// PlaidHolding represents an investment holding from Plaid
type PlaidHolding struct {
	AccountID         string
	SecurityID        string
	Symbol            string
	Name              string
	Quantity          float64
	InstitutionPrice  float64
	InstitutionValue  float64
	CostBasis         *float64
	InstitutionPriceAsOf *string
	AssetClass        string
}

// GetInvestmentHoldings fetches investment holdings from Plaid
func (ts *TransactionSync) GetInvestmentHoldings(ctx context.Context, accessToken string) ([]PlaidHolding, error) {
	req := plaid.NewInvestmentsHoldingsGetRequest(accessToken)
	resp, httpResp, err := ts.client.api.PlaidApi.InvestmentsHoldingsGet(ctx).InvestmentsHoldingsGetRequest(*req).Execute()
	if err != nil {
		// Try to extract more details from the response
		if httpResp != nil && httpResp.Body != nil {
			defer httpResp.Body.Close()
			body := make([]byte, 2048)
			n, _ := httpResp.Body.Read(body)
			if n > 0 {
				return nil, fmt.Errorf("failed to get investment holdings: %s", string(body[:n]))
			}
		}
		return nil, fmt.Errorf("failed to get investment holdings: %w", err)
	}

	// Build security lookup map
	securities := make(map[string]plaid.Security)
	for _, sec := range resp.GetSecurities() {
		securities[sec.GetSecurityId()] = sec
	}

	var holdings []PlaidHolding
	for _, h := range resp.GetHoldings() {
		securityID := h.GetSecurityId()
		security, ok := securities[securityID]
		if !ok {
			continue
		}

		holding := PlaidHolding{
			AccountID:        h.GetAccountId(),
			SecurityID:       securityID,
			Symbol:           security.GetTickerSymbol(),
			Name:             security.GetName(),
			Quantity:         h.GetQuantity(),
			InstitutionPrice: h.GetInstitutionPrice(),
			InstitutionValue: h.GetInstitutionValue(),
			AssetClass:       classifyAsset(security),
		}

		// Cost basis (optional)
		if cb, ok := h.GetCostBasisOk(); ok && cb != nil {
			holding.CostBasis = cb
		}

		// Price as of date (optional)
		if priceDate, ok := h.GetInstitutionPriceDatetimeOk(); ok && priceDate != nil {
			dateStr := priceDate.Format("2006-01-02")
			holding.InstitutionPriceAsOf = &dateStr
		} else if priceAsOf, ok := h.GetInstitutionPriceAsOfOk(); ok && priceAsOf != nil {
			holding.InstitutionPriceAsOf = priceAsOf
		}

		// If no symbol, use name or security type as symbol
		if holding.Symbol == "" {
			if security.GetName() != "" {
				holding.Symbol = security.GetName()
			} else {
				holding.Symbol = string(security.GetType())
			}
		}

		holdings = append(holdings, holding)
	}

	return holdings, nil
}

// classifyAsset determines asset class from Plaid security
func classifyAsset(sec plaid.Security) string {
	secType := string(sec.GetType())

	// Check for cash/money market
	if secType == "cash" {
		return "cash"
	}

	// Check for crypto
	if secType == "cryptocurrency" {
		return "crypto"
	}

	// Check for fixed income
	if secType == "fixed income" || secType == "mutual fund" {
		name := sec.GetName()
		if containsAny(name, []string{"bond", "fixed", "income", "treasury", "BOND"}) {
			return "bonds"
		}
	}

	// Check for international
	name := sec.GetName()
	symbol := sec.GetTickerSymbol()
	if containsAny(name, []string{"international", "emerging", "foreign", "global", "world", "ex-us"}) ||
		containsAny(symbol, []string{"VXUS", "VEA", "VWO", "IEFA", "EEM", "BNDX"}) {
		return "international"
	}

	// Default to US stocks
	if secType == "equity" || secType == "etf" || secType == "mutual fund" {
		return "us_stocks"
	}

	return "other"
}

// containsAny checks if s contains any of the substrings (case-insensitive)
func containsAny(s string, substrings []string) bool {
	lower := strings.ToLower(s)
	for _, sub := range substrings {
		if strings.Contains(lower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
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
