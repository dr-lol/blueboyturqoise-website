-- Plaid Integration Tables
-- Migration 004: Tables for storing Plaid access tokens and account links

-- Plaid Items (linked institutions)
-- Access tokens are AES-256-GCM encrypted before storage
CREATE TABLE IF NOT EXISTS plaid_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    item_id TEXT NOT NULL UNIQUE,              -- Plaid's item_id
    access_token_encrypted TEXT NOT NULL,       -- AES-256-GCM encrypted access token
    institution_id TEXT,                        -- Plaid institution ID (e.g., ins_3)
    institution_name TEXT,                      -- Human-readable name (e.g., Chase)
    sync_cursor TEXT,                           -- Cursor for /transactions/sync
    status TEXT DEFAULT 'active' CHECK (status IN ('active', 'error', 'pending_reauth', 'revoked')),
    error_code TEXT,                            -- Last error code if status is error
    error_message TEXT,                         -- Last error message
    consent_expiration DATETIME,                -- When consent expires (if applicable)
    last_synced DATETIME,                       -- Last successful sync
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Plaid Account Links (maps Plaid accounts to local accounts)
CREATE TABLE IF NOT EXISTS plaid_account_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    plaid_item_id INTEGER NOT NULL REFERENCES plaid_items(id) ON DELETE CASCADE,
    plaid_account_id TEXT NOT NULL,             -- Plaid's account_id
    local_account_id INTEGER REFERENCES accounts(id) ON DELETE SET NULL,
    account_name TEXT,                          -- Name from Plaid
    account_type TEXT,                          -- Type from Plaid (depository, credit, etc.)
    account_subtype TEXT,                       -- Subtype from Plaid (checking, savings, credit card, etc.)
    mask TEXT,                                  -- Last 4 digits
    current_balance REAL,                       -- Last known balance from Plaid
    available_balance REAL,                     -- Available balance from Plaid
    is_active INTEGER DEFAULT 1,                -- Whether to sync this account
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(plaid_item_id, plaid_account_id)
);

-- Index for looking up accounts by Plaid ID
CREATE INDEX IF NOT EXISTS idx_plaid_account_links_plaid_id ON plaid_account_links(plaid_account_id);
CREATE INDEX IF NOT EXISTS idx_plaid_account_links_local ON plaid_account_links(local_account_id);
CREATE INDEX IF NOT EXISTS idx_plaid_items_status ON plaid_items(status);

-- Index for transaction deduplication by plaid_id
CREATE INDEX IF NOT EXISTS idx_transactions_plaid_id ON transactions(plaid_id);
