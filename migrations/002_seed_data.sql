-- Seed Data: User's actual financial setup
-- Based on planning session data

-- ===== ACCOUNTS =====
INSERT INTO accounts (name, type, institution, balance, plaid_enabled) VALUES
    ('Chase Checking', 'checking', 'chase', 0, 0),
    ('Chase Credit Card', 'credit', 'chase', 0, 0),
    ('SoFi Savings', 'savings', 'sofi', 0, 0),
    ('Robinhood', 'brokerage', 'robinhood', 10000, 0),  -- Estimated ~$10k
    ('Voya 401k', '401k', 'voya', 0, 0),
    ('Betterment HSA', 'hsa', 'betterment', 0, 0),
    ('Betterment Roth IRA', 'roth_ira', 'betterment', 0, 0);

-- ===== CATEGORIES =====
-- Needs
INSERT INTO categories (name, type, monthly_budget, color) VALUES
    ('Housing', 'needs', 400, '#EF4444'),
    ('Transportation', 'needs', 200, '#F97316'),
    ('Groceries', 'needs', 400, '#84CC16'),
    ('Healthcare', 'needs', 100, '#06B6D4'),
    ('Bills', 'needs', 200, '#8B5CF6'),
    ('Debt', 'needs', 0, '#EC4899');

-- Wants
INSERT INTO categories (name, type, monthly_budget, color) VALUES
    ('Dining Out', 'wants', 200, '#F59E0B'),
    ('Entertainment', 'wants', 150, '#10B981'),
    ('Shopping', 'wants', 200, '#3B82F6'),
    ('Travel', 'wants', 0, '#6366F1'),
    ('Personal', 'wants', 100, '#A855F7'),
    ('Subscriptions', 'wants', 50, '#14B8A6');

-- Savings
INSERT INTO categories (name, type, monthly_budget, color) VALUES
    ('Emergency Fund', 'savings', 500, '#22C55E'),
    ('Retirement', 'savings', 1500, '#0EA5E9'),
    ('Investments', 'savings', 500, '#8B5CF6'),
    ('Goals', 'savings', 300, '#F43F5E');

-- ===== SUBCATEGORIES =====
-- Housing
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Housing'), 'Rent'),
    ((SELECT id FROM categories WHERE name = 'Housing'), 'Utilities'),
    ((SELECT id FROM categories WHERE name = 'Housing'), 'Internet');

-- Transportation
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Transportation'), 'Gas'),
    ((SELECT id FROM categories WHERE name = 'Transportation'), 'Insurance'),
    ((SELECT id FROM categories WHERE name = 'Transportation'), 'Maintenance');

-- Groceries
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Groceries'), 'Food'),
    ((SELECT id FROM categories WHERE name = 'Groceries'), 'Household');

-- Healthcare
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Healthcare'), 'Insurance'),
    ((SELECT id FROM categories WHERE name = 'Healthcare'), 'Medications'),
    ((SELECT id FROM categories WHERE name = 'Healthcare'), 'Doctor Visits');

-- Bills
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Bills'), 'Phone'),
    ((SELECT id FROM categories WHERE name = 'Bills'), 'Essential Subscriptions');

-- Dining Out
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Dining Out'), 'Restaurants'),
    ((SELECT id FROM categories WHERE name = 'Dining Out'), 'Coffee'),
    ((SELECT id FROM categories WHERE name = 'Dining Out'), 'Takeout');

-- Entertainment
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Entertainment'), 'Streaming'),
    ((SELECT id FROM categories WHERE name = 'Entertainment'), 'Gaming'),
    ((SELECT id FROM categories WHERE name = 'Entertainment'), 'Movies');

-- Shopping
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Shopping'), 'Clothes'),
    ((SELECT id FROM categories WHERE name = 'Shopping'), 'Electronics'),
    ((SELECT id FROM categories WHERE name = 'Shopping'), 'Hobbies');

-- Travel
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Travel'), 'Flights'),
    ((SELECT id FROM categories WHERE name = 'Travel'), 'Hotels'),
    ((SELECT id FROM categories WHERE name = 'Travel'), 'Activities');

-- Personal
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Personal'), 'Haircuts'),
    ((SELECT id FROM categories WHERE name = 'Personal'), 'Gym'),
    ((SELECT id FROM categories WHERE name = 'Personal'), 'Self-care');

-- Subscriptions
INSERT INTO subcategories (category_id, name) VALUES
    ((SELECT id FROM categories WHERE name = 'Subscriptions'), 'Streaming Services'),
    ((SELECT id FROM categories WHERE name = 'Subscriptions'), 'Software'),
    ((SELECT id FROM categories WHERE name = 'Subscriptions'), 'Other');

-- ===== GOALS =====
INSERT INTO goals (name, target_amount, current_amount, priority, recurring, status) VALUES
    ('Emergency Fund', 15498, 0, 1, NULL, 'active'),          -- 9 months * $1,722
    ('Max 401k 2027', 23500, 0, 2, NULL, 'active'),           -- 2027 limit
    ('Max Roth IRA 2027', 7000, 0, 3, NULL, 'active'),        -- 2027 limit
    ('House Down Payment', 25000, 0, 4, NULL, 'active'),      -- FHA-style
    ('Double Robinhood', 20000, 10000, 5, NULL, 'active'),    -- 2x ~$10k current
    ('Travel Fund', 5000, 0, 6, 'yearly', 'active');          -- Annual

-- ===== TARGET ALLOCATION =====
INSERT INTO target_allocation (asset_class, target_percent) VALUES
    ('us_stocks', 50),
    ('international', 20),
    ('growth', 15),
    ('bonds', 10),
    ('cash', 5);

-- ===== CONFIGURATION =====
INSERT INTO config (key, value) VALUES
    ('monthly_income', '6390'),
    ('monthly_needs', '1722'),
    ('large_transaction_threshold', '500'),
    ('budget_warning_percent', '80'),
    ('rebalance_threshold', '5'),
    ('emergency_fund_months', '9'),
    ('discord_webhook_url', ''),
    ('last_sync', '');

-- ===== SAMPLE CATEGORIZATION RULES =====
INSERT INTO categorization_rules (pattern, match_type, category_id, priority) VALUES
    ('TARGET', 'contains', (SELECT id FROM categories WHERE name = 'Shopping'), 1),
    ('WALMART', 'contains', (SELECT id FROM categories WHERE name = 'Groceries'), 1),
    ('KROGER', 'contains', (SELECT id FROM categories WHERE name = 'Groceries'), 1),
    ('COSTCO', 'contains', (SELECT id FROM categories WHERE name = 'Groceries'), 1),
    ('AMAZON', 'contains', (SELECT id FROM categories WHERE name = 'Shopping'), 1),
    ('UBER EATS', 'contains', (SELECT id FROM categories WHERE name = 'Dining Out'), 2),
    ('DOORDASH', 'contains', (SELECT id FROM categories WHERE name = 'Dining Out'), 2),
    ('GRUBHUB', 'contains', (SELECT id FROM categories WHERE name = 'Dining Out'), 2),
    ('STARBUCKS', 'contains', (SELECT id FROM categories WHERE name = 'Dining Out'), 1),
    ('NETFLIX', 'contains', (SELECT id FROM categories WHERE name = 'Subscriptions'), 1),
    ('SPOTIFY', 'contains', (SELECT id FROM categories WHERE name = 'Subscriptions'), 1),
    ('STEAM', 'contains', (SELECT id FROM categories WHERE name = 'Entertainment'), 1),
    ('SHELL', 'contains', (SELECT id FROM categories WHERE name = 'Transportation'), 1),
    ('EXXON', 'contains', (SELECT id FROM categories WHERE name = 'Transportation'), 1),
    ('BP', 'contains', (SELECT id FROM categories WHERE name = 'Transportation'), 1),
    ('GEICO', 'contains', (SELECT id FROM categories WHERE name = 'Transportation'), 2),
    ('STATE FARM', 'contains', (SELECT id FROM categories WHERE name = 'Transportation'), 2),
    ('CVS', 'contains', (SELECT id FROM categories WHERE name = 'Healthcare'), 1),
    ('WALGREENS', 'contains', (SELECT id FROM categories WHERE name = 'Healthcare'), 1);
