package plaid

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/plaid/plaid-go/v29/plaid"
)

// LinkServer handles the OAuth callback for Plaid Link
type LinkServer struct {
	client     *Client
	server     *http.Server
	result     *LinkResult
	err        error
	done       chan struct{}
	mu         sync.Mutex
}

// callbackRequest is the JSON sent from the browser
type callbackRequest struct {
	PublicToken string `json:"public_token"`
	Institution struct {
		Name string `json:"name"`
		ID   string `json:"institution_id"`
	} `json:"institution"`
}

// callbackResponse is sent back to the browser
type callbackResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// StartLinkFlow starts the Plaid Link flow
func (c *Client) StartLinkFlow(ctx context.Context) (*LinkResult, error) {
	// Create link token
	fmt.Println("Creating link token...")
	linkToken, err := c.CreateLinkToken(ctx, "finance-agent-user")
	if err != nil {
		return nil, fmt.Errorf("failed to create link token: %w", err)
	}

	// Create server
	ls := &LinkServer{
		client: c,
		done:   make(chan struct{}),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", ls.handleIndex(linkToken))
	mux.HandleFunc("/callback", ls.handleCallback(ctx))

	ls.server = &http.Server{
		Addr:    ":8484",
		Handler: mux,
	}

	// Start server in background
	go func() {
		if err := ls.server.ListenAndServe(); err != http.ErrServerClosed {
			ls.mu.Lock()
			ls.err = err
			ls.mu.Unlock()
			close(ls.done)
		}
	}()

	// Give server a moment to start
	time.Sleep(100 * time.Millisecond)

	// Open browser
	url := "http://localhost:8484"
	fmt.Printf("Opening browser to %s...\n", url)
	fmt.Println("If the browser doesn't open, navigate to this URL manually.")
	fmt.Println()

	if err := openBrowser(url); err != nil {
		fmt.Printf("Could not open browser automatically: %v\n", err)
	}

	// Wait for completion or timeout
	select {
	case <-ls.done:
		// Completed
	case <-ctx.Done():
		ls.mu.Lock()
		ls.err = ctx.Err()
		ls.mu.Unlock()
	case <-time.After(5 * time.Minute):
		ls.mu.Lock()
		ls.err = fmt.Errorf("link flow timed out after 5 minutes")
		ls.mu.Unlock()
	}

	// Shutdown server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ls.server.Shutdown(shutdownCtx)

	ls.mu.Lock()
	defer ls.mu.Unlock()
	return ls.result, ls.err
}

func (ls *LinkServer) handleIndex(linkToken string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(LinkHTML(linkToken, ls.client.GetEnvironment())))
	}
}

func (ls *LinkServer) handleCallback(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			json.NewEncoder(w).Encode(callbackResponse{Success: false, Error: "method not allowed"})
			return
		}

		var req callbackRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(callbackResponse{Success: false, Error: "invalid request"})
			return
		}

		fmt.Printf("Exchanging public token for %s...\n", req.Institution.Name)

		result, err := ls.client.ExchangePublicToken(ctx, req.PublicToken)
		if err != nil {
			json.NewEncoder(w).Encode(callbackResponse{Success: false, Error: err.Error()})
			return
		}

		ls.mu.Lock()
		ls.result = result
		ls.mu.Unlock()

		json.NewEncoder(w).Encode(callbackResponse{Success: true})

		// Signal completion after a brief delay to allow response to be sent
		go func() {
			time.Sleep(500 * time.Millisecond)
			close(ls.done)
		}()
	}
}

// openBrowser opens the default browser to the specified URL
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // linux and others
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

// StartUpdateLinkFlow starts the Plaid Link flow in update mode (to add products)
func (c *Client) StartUpdateLinkFlow(ctx context.Context, accessToken string, additionalProducts []string) (*LinkResult, error) {
	// Create link token for update mode
	fmt.Println("Creating update link token...")
	linkToken, err := c.CreateUpdateLinkToken(ctx, accessToken, additionalProducts)
	if err != nil {
		return nil, fmt.Errorf("failed to create update link token: %w", err)
	}

	// Create server
	ls := &LinkServer{
		client: c,
		done:   make(chan struct{}),
	}

	// For update mode, we just need to complete the link flow (no token exchange needed)
	var updateResult *LinkResult
	var updateMu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/", ls.handleIndex(linkToken))
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			json.NewEncoder(w).Encode(callbackResponse{Success: false, Error: "method not allowed"})
			return
		}

		// In update mode, we just get a success confirmation, not a new public token
		// Get current accounts
		acctReq := plaid.NewAccountsGetRequest(accessToken)
		acctResp, _, err := c.api.PlaidApi.AccountsGet(ctx).AccountsGetRequest(*acctReq).Execute()
		if err != nil {
			json.NewEncoder(w).Encode(callbackResponse{Success: false, Error: err.Error()})
			return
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

		updateMu.Lock()
		updateResult = &LinkResult{
			Accounts: accounts,
		}
		updateMu.Unlock()

		json.NewEncoder(w).Encode(callbackResponse{Success: true})

		// Signal completion
		go func() {
			time.Sleep(500 * time.Millisecond)
			close(ls.done)
		}()
	})

	ls.server = &http.Server{
		Addr:    ":8484",
		Handler: mux,
	}

	// Start server in background
	go func() {
		if err := ls.server.ListenAndServe(); err != http.ErrServerClosed {
			ls.mu.Lock()
			ls.err = err
			ls.mu.Unlock()
			close(ls.done)
		}
	}()

	// Give server a moment to start
	time.Sleep(100 * time.Millisecond)

	// Open browser
	url := "http://localhost:8484"
	fmt.Printf("Opening browser to %s...\n", url)
	fmt.Println("Complete the link update in your browser to enable investments.")
	fmt.Println()

	if err := openBrowser(url); err != nil {
		fmt.Printf("Could not open browser automatically: %v\n", err)
	}

	// Wait for completion or timeout
	select {
	case <-ls.done:
		// Completed
	case <-ctx.Done():
		ls.mu.Lock()
		ls.err = ctx.Err()
		ls.mu.Unlock()
	case <-time.After(5 * time.Minute):
		ls.mu.Lock()
		ls.err = fmt.Errorf("link update flow timed out after 5 minutes")
		ls.mu.Unlock()
	}

	// Shutdown server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ls.server.Shutdown(shutdownCtx)

	ls.mu.Lock()
	defer ls.mu.Unlock()
	if ls.err != nil {
		return nil, ls.err
	}

	updateMu.Lock()
	defer updateMu.Unlock()
	return updateResult, nil
}

