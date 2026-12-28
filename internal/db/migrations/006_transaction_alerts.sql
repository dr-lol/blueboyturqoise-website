-- Migration 006: Transaction and milestone alert tracking tables
-- Prevents duplicate alerts for the same event

-- Track alerts sent for specific transactions
CREATE TABLE IF NOT EXISTS transaction_alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    transaction_id INTEGER NOT NULL,
    alert_type TEXT NOT NULL CHECK (alert_type IN ('large_transaction', 'bill_paid', 'savings_transfer')),
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(transaction_id, alert_type),
    FOREIGN KEY (transaction_id) REFERENCES transactions(id)
);

-- Track low balance alerts (one per day per account)
CREATE TABLE IF NOT EXISTS balance_alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id INTEGER NOT NULL,
    alert_type TEXT NOT NULL CHECK (alert_type IN ('low_balance', 'high_balance')),
    balance REAL NOT NULL,
    alert_date DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (account_id) REFERENCES accounts(id)
);

-- Track goal milestone alerts (25%, 50%, 75%, 100%)
CREATE TABLE IF NOT EXISTS goal_alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    goal_id INTEGER NOT NULL,
    milestone INTEGER NOT NULL CHECK (milestone IN (25, 50, 75, 100)),
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(goal_id, milestone),
    FOREIGN KEY (goal_id) REFERENCES goals(id)
);

-- Track savings milestone alerts ($1k, $2k, $5k, etc.)
CREATE TABLE IF NOT EXISTS savings_milestone_alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id INTEGER NOT NULL,
    milestone INTEGER NOT NULL,
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(account_id, milestone),
    FOREIGN KEY (account_id) REFERENCES accounts(id)
);

-- Index for faster lookups
CREATE INDEX IF NOT EXISTS idx_transaction_alerts_txid ON transaction_alerts(transaction_id);
CREATE INDEX IF NOT EXISTS idx_balance_alerts_account ON balance_alerts(account_id, alert_date);
CREATE INDEX IF NOT EXISTS idx_goal_alerts_goal ON goal_alerts(goal_id);
CREATE INDEX IF NOT EXISTS idx_savings_milestone_account ON savings_milestone_alerts(account_id);
