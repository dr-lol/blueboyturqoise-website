package plaid

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/plaid/plaid-go/v29/plaid"
)

// Client wraps the Plaid API client
type Client struct {
	api           *plaid.APIClient
	clientID      string
	secret        string
	env           plaid.Environment
	encryptionKey []byte
}

// NewClient creates a new Plaid client from environment variables
func NewClient() (*Client, error) {
	clientID := os.Getenv("PLAID_CLIENT_ID")
	secret := os.Getenv("PLAID_SECRET")
	envStr := os.Getenv("PLAID_ENV")

	if clientID == "" || secret == "" {
		return nil, errors.New("PLAID_CLIENT_ID and PLAID_SECRET must be set")
	}

	var env plaid.Environment
	switch envStr {
	case "production", "development":
		// Development uses production URL with development credentials
		env = plaid.Production
		envName = envStr
	case "sandbox", "":
		env = plaid.Sandbox
		envName = "sandbox"
	default:
		return nil, errors.New("PLAID_ENV must be sandbox, development, or production")
	}

	encKey, err := GetEncryptionKey()
	if err != nil {
		return nil, err
	}

	config := plaid.NewConfiguration()
	config.AddDefaultHeader("PLAID-CLIENT-ID", clientID)
	config.AddDefaultHeader("PLAID-SECRET", secret)
	config.UseEnvironment(env)

	return &Client{
		api:           plaid.NewAPIClient(config),
		clientID:      clientID,
		secret:        secret,
		env:           env,
		encryptionKey: encKey,
	}, nil
}

// envName stores the original environment name for display
var envName string

// GetEnvironment returns the current Plaid environment
func (c *Client) GetEnvironment() string {
	return envName
}

// CreateLinkToken creates a link token for Plaid Link initialization
func (c *Client) CreateLinkToken(ctx context.Context, userID string) (string, error) {
	user := plaid.LinkTokenCreateRequestUser{
		ClientUserId: userID,
	}

	req := plaid.NewLinkTokenCreateRequest(
		"Finance Agent",
		"en",
		[]plaid.CountryCode{plaid.COUNTRYCODE_US},
		user,
	)
	req.SetProducts([]plaid.Products{plaid.PRODUCTS_TRANSACTIONS, plaid.PRODUCTS_INVESTMENTS})

	resp, httpResp, err := c.api.PlaidApi.LinkTokenCreate(ctx).LinkTokenCreateRequest(*req).Execute()
	if err != nil {
		if httpResp != nil && httpResp.Body != nil {
			defer httpResp.Body.Close()
			body := make([]byte, 1024)
			n, _ := httpResp.Body.Read(body)
			if n > 0 {
				return "", fmt.Errorf("%w: %s", err, string(body[:n]))
			}
		}
		return "", formatPlaidError(err)
	}

	return resp.GetLinkToken(), nil
}

// ExchangePublicToken exchanges a public token for an access token
func (c *Client) ExchangePublicToken(ctx context.Context, publicToken string) (*LinkResult, error) {
	exchangeReq := plaid.NewItemPublicTokenExchangeRequest(publicToken)
	exchangeResp, _, err := c.api.PlaidApi.ItemPublicTokenExchange(ctx).ItemPublicTokenExchangeRequest(*exchangeReq).Execute()
	if err != nil {
		return nil, err
	}

	accessToken := exchangeResp.GetAccessToken()
	itemID := exchangeResp.GetItemId()

	// Get item info for institution
	itemReq := plaid.NewItemGetRequest(accessToken)
	itemResp, _, err := c.api.PlaidApi.ItemGet(ctx).ItemGetRequest(*itemReq).Execute()
	if err != nil {
		return nil, err
	}

	item := itemResp.GetItem()
	institutionID := item.GetInstitutionId()

	// Get institution name
	var institutionName string
	if institutionID != "" {
		instReq := plaid.NewInstitutionsGetByIdRequest(institutionID, []plaid.CountryCode{plaid.COUNTRYCODE_US})
		instResp, _, err := c.api.PlaidApi.InstitutionsGetById(ctx).InstitutionsGetByIdRequest(*instReq).Execute()
		if err == nil {
			institutionName = instResp.Institution.GetName()
		}
	}

	// Get accounts
	acctReq := plaid.NewAccountsGetRequest(accessToken)
	acctResp, _, err := c.api.PlaidApi.AccountsGet(ctx).AccountsGetRequest(*acctReq).Execute()
	if err != nil {
		return nil, err
	}

	var accounts []PlaidAccountInfo
	for _, acct := range acctResp.GetAccounts() {
		accounts = append(accounts, PlaidAccountInfo{
			AccountID: acct.GetAccountId(),
			Name:      acct.GetName(),
			Type:      string(acct.GetType()),
			Subtype:   string(acct.GetSubtype()),
			Mask:      acct.GetMask(),
		})
	}

	return &LinkResult{
		ItemID:          itemID,
		AccessToken:     accessToken,
		InstitutionID:   institutionID,
		InstitutionName: institutionName,
		Accounts:        accounts,
	}, nil
}

// EncryptAccessToken encrypts an access token for storage
func (c *Client) EncryptAccessToken(accessToken string) (string, error) {
	return Encrypt(accessToken, c.encryptionKey)
}

// DecryptAccessToken decrypts a stored access token
func (c *Client) DecryptAccessToken(encrypted string) (string, error) {
	return Decrypt(encrypted, c.encryptionKey)
}

// RemoveItem removes an item from Plaid (revokes access token)
func (c *Client) RemoveItem(ctx context.Context, accessToken string) error {
	req := plaid.NewItemRemoveRequest(accessToken)
	_, _, err := c.api.PlaidApi.ItemRemove(ctx).ItemRemoveRequest(*req).Execute()
	return err
}

// CreateUpdateLinkToken creates a link token for updating an existing item (e.g., adding products)
func (c *Client) CreateUpdateLinkToken(ctx context.Context, accessToken string, additionalProducts []string) (string, error) {
	user := plaid.LinkTokenCreateRequestUser{
		ClientUserId: "finance-agent-user",
	}

	req := plaid.NewLinkTokenCreateRequest(
		"Finance Agent",
		"en",
		[]plaid.CountryCode{plaid.COUNTRYCODE_US},
		user,
	)

	// Set access token for update mode
	req.SetAccessToken(accessToken)

	// Convert additional products to Plaid Products enum
	// Use additional_consented_products for adding products post-link
	var products []plaid.Products
	for _, p := range additionalProducts {
		switch p {
		case "investments":
			products = append(products, plaid.PRODUCTS_INVESTMENTS)
		case "transactions":
			products = append(products, plaid.PRODUCTS_TRANSACTIONS)
		case "auth":
			products = append(products, plaid.PRODUCTS_AUTH)
		case "identity":
			products = append(products, plaid.PRODUCTS_IDENTITY)
		case "liabilities":
			products = append(products, plaid.PRODUCTS_LIABILITIES)
		}
	}

	if len(products) > 0 {
		// Use additional_consented_products for consent-based product addition
		req.SetAdditionalConsentedProducts(products)
	}

	resp, httpResp, err := c.api.PlaidApi.LinkTokenCreate(ctx).LinkTokenCreateRequest(*req).Execute()
	if err != nil {
		if httpResp != nil && httpResp.Body != nil {
			defer httpResp.Body.Close()
			body := make([]byte, 1024)
			n, _ := httpResp.Body.Read(body)
			if n > 0 {
				return "", fmt.Errorf("%w: %s", err, string(body[:n]))
			}
		}
		return "", formatPlaidError(err)
	}

	return resp.GetLinkToken(), nil
}

// API returns the underlying Plaid API client for advanced operations
func (c *Client) API() *plaid.APIClient {
	return c.api
}

// formatPlaidError extracts detailed error info from Plaid API errors
func formatPlaidError(err error) error {
	var genericErr *plaid.GenericOpenAPIError
	if errors.As(err, &genericErr) {
		return fmt.Errorf("%s - %s", err.Error(), string(genericErr.Body()))
	}
	return err
}
