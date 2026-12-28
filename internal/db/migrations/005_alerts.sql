-- Budget Alerts Tracking
-- Migration 005: Tables for tracking sent budget alerts (anti-spam)

-- Budget Alerts (tracks which alerts have been sent per pay period)
CREATE TABLE IF NOT EXISTS budget_alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT NOT NULL,              -- Category name (Groceries, Dining Out, etc.)
    threshold_type TEXT NOT NULL CHECK (threshold_type IN ('warning', 'breach')),
    pay_period_start DATE NOT NULL,       -- Start of the pay period for deduplication
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(category, threshold_type, pay_period_start)
);

-- Index for quick lookup
CREATE INDEX IF NOT EXISTS idx_budget_alerts_lookup ON budget_alerts(category, pay_period_start);
