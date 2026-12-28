-- Add missing categories
INSERT OR IGNORE INTO categories (name, type) VALUES ('Income', 'income');
INSERT OR IGNORE INTO categories (name, type) VALUES ('Transfer', 'transfer');

-- Get the new category IDs (they'll be 17 and 18)
-- We'll reference by name in a subquery

-- Clear existing rules and add comprehensive set
DELETE FROM categorization_rules;

-- ===================
-- INCOME
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PAYROLL', 'contains', id, 100 FROM categories WHERE name = 'Income';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DIRECT DEP', 'contains', id, 100 FROM categories WHERE name = 'Income';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Yum Connect LLC', 'contains', id, 100 FROM categories WHERE name = 'Income';

-- ===================
-- TRANSFERS (exclude from budget)
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Payment To Chase Card', 'contains', id, 100 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Payment Thank You', 'contains', id, 100 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ZELLE', 'contains', id, 90 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Sofi Bank Transfer', 'contains', id, 90 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Online Transfer', 'contains', id, 90 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'VENMO', 'contains', id, 90 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CASH APP', 'contains', id, 90 FROM categories WHERE name = 'Transfer';

-- ===================
-- INVESTMENTS
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Robinhood', 'contains', id, 80 FROM categories WHERE name = 'Investments';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Betterment', 'contains', id, 80 FROM categories WHERE name = 'Investments';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'FIDELITY', 'contains', id, 80 FROM categories WHERE name = 'Investments';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'VANGUARD', 'contains', id, 80 FROM categories WHERE name = 'Investments';

-- ===================
-- BILLS & UTILITIES
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'T-Mobile', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WINDSTREAM', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SPECTRUM', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'COMCAST', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AT&T', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'VERIZON', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ELECTRIC', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Louisville Gas', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WATER BILL', 'contains', id, 70 FROM categories WHERE name = 'Bills';

-- ===================
-- DEBT PAYMENTS
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Vw Credit', 'contains', id, 70 FROM categories WHERE name = 'Debt';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Synchrony Bank', 'contains', id, 70 FROM categories WHERE name = 'Debt';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AUTO LOAN', 'contains', id, 70 FROM categories WHERE name = 'Debt';

-- ===================
-- GROCERIES
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'KROGER', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ALDI', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PUBLIX', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WHOLE FOODS', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TRADER JOE', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SAFEWAY', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'FOOD LION', 'contains', id, 60 FROM categories WHERE name = 'Groceries';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'COSTCO', 'contains', id, 60 FROM categories WHERE name = 'Groceries';

-- ===================
-- DINING OUT (Restaurants & Fast Food)
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'EL ACAPULCO', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TACO BELL', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PAPA JOHNS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ROOSTERS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ZAXBY', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'QDOBA', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CHIPOTLE', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MCDONALDS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MCDONALD', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'STARBUCKS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT '7 BREW', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DOORDASH', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'UBER EATS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'GRUBHUB', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CHICK-FIL-A', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PANERA', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DUNKIN', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WENDY', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SUBWAY', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WILD EGGS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'BONANNOS', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PIZZ', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TST*', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LIQUOR', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';

-- ===================
-- TRANSPORTATION (Gas, Auto, Rideshare)
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SHELL', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'EXXON', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CHEVRON', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'BP ', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SPEEDWAY', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'THORNTONS', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LYFT', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'UBER ', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PARKING', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'GEICO', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'STATE FARM', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PROGRESSIVE', 'contains', id, 60 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TOWN AND COUNTRY FORD', 'contains', id, 60 FROM categories WHERE name = 'Transportation';

-- ===================
-- SUBSCRIPTIONS
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'NETFLIX', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SPOTIFY', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'HULU', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DISNEY+', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'HBO', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PARAMOUNT+', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PARAMOUNT', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PEACOCK', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'NFL+', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'RCH NFL', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'YOUTUBE', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'APPLE.COM/BILL', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AMAZON PRIME', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Amazon Prime', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Patreon', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ANTHROPIC', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CLAUDE', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CLOUDFLARE', 'contains', id, 60 FROM categories WHERE name = 'Subscriptions';

-- ===================
-- SHOPPING
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AMAZON', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AMZN', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TARGET', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WALMART', 'contains', id, 45 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WM SUPERCENTER', 'contains', id, 45 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WAL-MART', 'contains', id, 45 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Wm.Com', 'contains', id, 45 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'BEST BUY', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'HOME DEPOT', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LOWES', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LOWE', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'IKEA', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ETSY', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'EBAY', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'eBay', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DMI* DELL', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Bambulab', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ZIPSTRING', 'contains', id, 50 FROM categories WHERE name = 'Shopping';

-- ===================
-- ENTERTAINMENT
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'STEAM', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PLAYSTATION', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'XBOX', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'NINTENDO', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MINECRAFT', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'BETMGM', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DRAFTKINGS', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'FANDUEL', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PKMN.GG', 'contains', id, 60 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AMC', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'REGAL', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CINEMARK', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';

-- ===================
-- TRAVEL
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'HOTEL', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CANDLEWOOD', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'OMNI ', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MGM', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WELCOME TO LV', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LAS VEGAS', 'contains', id, 55 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AIRBNB', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'AIRLINE', 'contains', id, 60 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DELTA', 'contains', id, 55 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'UNITED', 'contains', id, 55 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SOUTHWEST', 'contains', id, 55 FROM categories WHERE name = 'Travel';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SDF The Finish Line', 'contains', id, 55 FROM categories WHERE name = 'Travel';

-- ===================
-- HEALTHCARE
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CVS', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WALGREENS', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PHARMACY', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DOCTOR', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MEDICAL', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'HOSPITAL', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DENTAL', 'contains', id, 60 FROM categories WHERE name = 'Healthcare';

-- ===================
-- PERSONAL (ATM, misc)
-- ===================
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Non-Chase ATM', 'contains', id, 50 FROM categories WHERE name = 'Personal';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ATM Withdraw', 'contains', id, 50 FROM categories WHERE name = 'Personal';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'DERB E CIGS', 'contains', id, 50 FROM categories WHERE name = 'Personal';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'VAPE', 'contains', id, 50 FROM categories WHERE name = 'Personal';

-- Additional rules for remaining uncategorized

-- More dining patterns
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'EL ACAPULCO MEXICAN', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'JUNO JAPANESE', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TEXAS ROADHOUSE', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'PENN STATION', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MAX ORIENT', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LITTLE CAESAR', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'CHILI', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'POPEYES', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'STEAK-N-SHAKE', 'contains', id, 60 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'WAWA', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'FREDDY', 'contains', id, 55 FROM categories WHERE name = 'Dining Out';

-- More bills
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Louisville Water', 'contains', id, 70 FROM categories WHERE name = 'Bills';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Bullitt County Board', 'contains', id, 70 FROM categories WHERE name = 'Bills';

-- More shopping
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'KOHL', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'ZALES', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'TCGPLAYER', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'BLAST OFF GAMING', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'JOHNNY''S SELECTED SEED', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'SKYLIGHT FRAME', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'COMFRT', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'GARLIC GODS', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MINUTEKEY', 'contains', id, 50 FROM categories WHERE name = 'Shopping';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MICROSOFT', 'contains', id, 50 FROM categories WHERE name = 'Shopping';

-- More entertainment
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'STRIKE & SPARE', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'EVANS ORCHARD', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Twinspires', 'contains', id, 55 FROM categories WHERE name = 'Entertainment';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'GOOGLE *NFL', 'contains', id, 55 FROM categories WHERE name = 'Subscriptions';

-- More personal
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LAMOUR NAILS', 'contains', id, 50 FROM categories WHERE name = 'Personal';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'NAIL', 'contains', id, 45 FROM categories WHERE name = 'Personal';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'LIME*RIDE', 'contains', id, 50 FROM categories WHERE name = 'Transportation';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'MLT (SCHOOL)', 'contains', id, 50 FROM categories WHERE name = 'Personal';

-- Fix case sensitivity issues - add lowercase variants for the main ones
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Payment Thank You-Mobile', 'contains', id, 100 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Payment Thank You - Web', 'contains', id, 100 FROM categories WHERE name = 'Transfer';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Robinhood Debits', 'contains', id, 80 FROM categories WHERE name = 'Investments';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Robinhood Credits', 'contains', id, 80 FROM categories WHERE name = 'Investments';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Vw Credit, Inc', 'contains', id, 70 FROM categories WHERE name = 'Debt';
INSERT INTO categorization_rules (pattern, match_type, category_id, priority)
SELECT 'Yum Connect', 'contains', id, 100 FROM categories WHERE name = 'Income';
