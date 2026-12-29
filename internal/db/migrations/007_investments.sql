-- Add Plaid investment holdings support
-- Adds plaid_holding_id and plaid_security_id to track holdings from Plaid

ALTER TABLE holdings ADD COLUMN plaid_holding_id TEXT;
ALTER TABLE holdings ADD COLUMN plaid_security_id TEXT;
ALTER TABLE holdings ADD COLUMN institution_price REAL;
ALTER TABLE holdings ADD COLUMN institution_price_as_of DATE;

CREATE INDEX IF NOT EXISTS idx_holdings_plaid ON holdings(plaid_holding_id);
