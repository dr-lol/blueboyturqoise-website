# Finance Agent - Design & Implementation Plan

## Overview

A local-first personal finance agent that provides:
- **Tracking**: Transactions, budgets, investments, net worth
- **Advisory**: Risk planning, savings optimization, income exploration
- **Alerts**: Discord notifications for budget, transactions, investments
- **Interface**: CLI for quick ops + Web dashboard for deep dives

---

## User Profile

| Attribute | Value |
|-----------|-------|
| Take-home income | ~$6,390/month |
| Fixed expenses | ~$1,722/month (bills + rent) |
| Discretionary | ~$4,668/month |
| Current investments | ~$156k |
| Net worth | ~$138k |
| Risk tolerance | Aggressive |
| Emergency fund target | 6-12 months expenses |

### Accounts
| Account | Type | Integration |
|---------|------|-------------|
| Chase | Checking + CC | TBD (research alternatives) |
| SoFi | Savings | TBD |
| Robinhood | Brokerage | TBD |
| Voya | 401k | Manual/CSV |
| Betterment | HSA + Roth IRA | Manual/CSV |

### Integration Strategy
- **Research alternatives to Plaid** (~$300/year):
  - Teller.io (may be cheaper/free for personal use)
  - SimpleFIN (privacy-focused, subscription)
  - Manual bank CSV exports (free, more effort)
  - Screen scraping with Playwright (free, fragile)
- **Decision**: Start with CSV import, evaluate automation later
- **Historical data**: Import full 2026 for trend analysis

---

## Core Use Cases

### UC1: Weekly Financial Review
**Trigger**: User runs `finance review` or visits dashboard
**Flow**:
1. Sync latest transactions from Plaid
2. Categorize new transactions (auto + manual review)
3. Show spending vs budget by category
4. Show investment performance & allocation
5. Highlight any alerts or action items
6. Provide AI-generated insights and recommendations

### UC2: On-Demand Queries
**Trigger**: User asks CLI a question
**Examples**:
- "How much did I spend on dining out this month?"
- "Am I on track for my savings goal?"
- "What's my current asset allocation?"
- "Should I rebalance my portfolio?"

### UC3: Budget Alerts
**Trigger**: Automated daily check
**Conditions**:
- Category spending hits 80% of budget → Warning
- Category spending exceeds budget → Alert
- Unusual spending pattern detected → Notification

### UC4: Large Transaction Alerts
**Trigger**: New transaction synced
**Condition**: Transaction amount ≥ $500
**Action**: Discord notification with details

### UC5: Investment Monitoring
**Trigger**: Automated weekly check
**Checks**:
- Portfolio drift from target allocation (>5% variance)
- Contribution room in tax-advantaged accounts
- Rebalancing opportunities
- Market conditions relevant to holdings

### UC6: Scenario Planning
**Trigger**: User requests analysis
**Scenarios**:
- "What if I lose my job?" → Show runway, expense cuts
- "What if inflation hits 8%?" → Show purchasing power impact
- "What if market drops 30%?" → Show portfolio impact, recovery time

### UC7: Income Opportunity Exploration
**Trigger**: User requests exploration
**Analysis**:
- Passive income potential (dividend yield optimization)
- Skills monetization (IT consulting rates, freelance dev)
- Asset utilization (3D printing services, etc.)

---

## Data Model

### Core Entities

```
┌─────────────────┐     ┌─────────────────┐
│    Account      │     │   Transaction   │
├─────────────────┤     ├─────────────────┤
│ id              │────<│ id              │
│ name            │     │ account_id      │
│ type            │     │ date            │
│ institution     │     │ amount          │
│ plaid_id?       │     │ description     │
│ balance         │     │ category_id     │
│ last_synced     │     │ subcategory_id  │
└─────────────────┘     │ merchant        │
                        │ plaid_id?       │
                        │ is_recurring    │
                        └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│    Category     │     │   Subcategory   │
├─────────────────┤     ├─────────────────┤
│ id              │────<│ id              │
│ name            │     │ category_id     │
│ type (N/W/S)    │     │ name            │
│ monthly_budget  │     │ monthly_budget? │
│ color           │     └─────────────────┘
└─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│   Investment    │     │    Holding      │
├─────────────────┤     ├─────────────────┤
│ id              │────<│ id              │
│ account_id      │     │ investment_id   │
│ type (401k/IRA) │     │ symbol          │
│ balance         │     │ shares          │
│ last_updated    │     │ cost_basis      │
└─────────────────┘     │ current_value   │
                        │ asset_class     │
                        └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│     Budget      │     │      Goal       │
├─────────────────┤     ├─────────────────┤
│ id              │     │ id              │
│ month           │     │ name            │
│ category_id     │     │ target_amount   │
│ planned_amount  │     │ current_amount  │
│ actual_amount   │     │ target_date     │
└─────────────────┘     │ priority        │
                        └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│  NetWorthSnap   │     │     Alert       │
├─────────────────┤     ├─────────────────┤
│ id              │     │ id              │
│ date            │     │ type            │
│ total_assets    │     │ message         │
│ total_liabilities│    │ severity        │
│ net_worth       │     │ created_at      │
│ breakdown (JSON)│     │ acknowledged    │
└─────────────────┘     └─────────────────┘
```

### Budget Categories (Detailed)

**Needs (Target: 50%)**
- Housing: Rent, Utilities, Internet
- Transportation: Gas, Car Insurance, Maintenance
- Groceries: Food, Household supplies
- Healthcare: Insurance, Medications, Doctor visits
- Debt: Student loans, Car payments
- Bills: Phone, Subscriptions (essential)

**Wants (Target: 30%)**
- Dining Out: Restaurants, Coffee shops, Takeout
- Entertainment: Streaming, Gaming, Movies
- Shopping: Clothes, Electronics, Hobbies
- Travel: Flights, Hotels, Activities
- Personal: Haircuts, Gym, Self-care
- Subscriptions: Non-essential (Spotify, etc.)

**Savings (Target: 20%+)**
- Emergency Fund: Cash reserves
- Retirement: 401k, IRA contributions
- Investments: Brokerage, HSA
- Goals: Specific savings targets

---

## Target Asset Allocation

Based on aggressive risk profile:

| Asset Class | Target % | Current Holdings |
|-------------|----------|------------------|
| US Stocks | 50% | VOO, VTI |
| International | 20% | VXUS |
| Growth/Tech | 15% | QQQ, individual |
| Bonds | 10% | BND |
| Cash/Stable | 5% | HYSA |

Rebalancing trigger: >5% drift from target

---

## Risk Scenarios

### Scenario 1: Job Loss
**Assumptions**:
- 6 months to find new job
- Unemployment benefits: ~$500/week (varies by state)

**Analysis**:
- Current monthly expenses: ~$1,722 (needs only)
- Emergency fund needed: $10,332 - $20,664 (6-12 months)
- Current liquid savings: [to be calculated]
- Runway with no income: X months
- Runway with unemployment: X months

**Recommendations**:
- Minimum emergency fund threshold
- Expense reduction playbook (cut wants first)

### Scenario 2: Market Crash (-30%)
**Analysis**:
- Current portfolio: ~$156k
- Post-crash value: ~$109k
- Recovery time (historical avg): 2-4 years
- Impact on retirement timeline: [calculate]

**Recommendations**:
- Dollar-cost averaging opportunity
- Rebalancing actions
- Tax-loss harvesting potential

### Scenario 3: High Inflation (8%+)
**Analysis**:
- Purchasing power erosion per year
- Real returns needed to maintain value
- Inflation-resistant holdings (I-bonds, TIPS, commodities)

**Recommendations**:
- Allocation adjustments
- I-bond purchase timing ($10k/year limit)

---

## Technical Architecture

```
┌─────────────────────────────────────────────────────────┐
│                     CLI Interface                        │
│  finance [command] [args]                               │
│  - sync    : Pull latest transactions                   │
│  - review  : Weekly review summary                      │
│  - ask     : Natural language query                     │
│  - budget  : View/edit budgets                          │
│  - invest  : Investment analysis                        │
│  - alert   : Manage alerts                              │
│  - scenario: Run risk scenarios                         │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                    Core Engine                           │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐       │
│  │ Transaction │ │  Budget     │ │ Investment  │       │
│  │ Manager     │ │  Manager    │ │ Manager     │       │
│  └─────────────┘ └─────────────┘ └─────────────┘       │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐       │
│  │ Alert       │ │ Scenario    │ │ Advisory    │       │
│  │ Engine      │ │ Engine      │ │ Engine      │       │
│  └─────────────┘ └─────────────┘ └─────────────┘       │
└─────────────────────────────────────────────────────────┘
                           │
          ┌────────────────┼────────────────┐
          ▼                ▼                ▼
┌─────────────────┐ ┌─────────────┐ ┌─────────────────┐
│   SQLite DB     │ │ Plaid API   │ │ Discord Webhook │
│   (Local)       │ │ (Optional)  │ │ (Alerts)        │
└─────────────────┘ └─────────────┘ └─────────────────┘

┌─────────────────────────────────────────────────────────┐
│                   Web Dashboard                          │
│  Tabs: Budget | Investments | Goals | Scenarios | Config│
│  Framework: Svelte/SvelteKit (lightweight, fast)        │
│  Runs locally: http://localhost:3000                    │
└─────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────┐
│                    Scheduler                             │
│  - Daily: Transaction sync, budget alerts              │
│  - Weekly: Investment check, net worth snapshot        │
│  - Monthly: Full report, goal progress                 │
└─────────────────────────────────────────────────────────┘
```

---

## CLI Commands (Detailed)

### Transaction Management
```bash
finance sync                    # Sync all Plaid accounts
finance sync --account chase    # Sync specific account
finance import voya.csv         # Import manual CSV
finance transactions            # List recent transactions
finance transactions --month    # This month's transactions
finance categorize              # Review uncategorized transactions
```

### Budget Management
```bash
finance budget                  # Show current month budget status
finance budget --category food  # Specific category breakdown
finance budget set dining 300   # Set monthly budget for category
finance budget history          # Historical spending trends
```

### Investment Management
```bash
finance invest                  # Portfolio overview
finance invest allocation       # Current vs target allocation
finance invest rebalance        # Rebalancing recommendations
finance invest tax              # Tax optimization suggestions
finance invest contribute       # Contribution room analysis
```

### Advisory & Planning
```bash
finance ask "question"          # Natural language query
finance scenario job-loss       # Run job loss scenario
finance scenario crash --pct 30 # Run market crash scenario
finance scenario inflation 8    # Run inflation scenario
finance income                  # Income opportunity analysis
```

### Alerts & Configuration
```bash
finance alerts                  # View pending alerts
finance alerts ack <id>         # Acknowledge alert
finance config                  # View/edit configuration
finance config plaid setup      # Setup Plaid connection
```

---

## Web Dashboard Tabs

### Tab 1: Overview
- Net worth trend chart
- Month spending vs budget (donut chart)
- Recent transactions (last 10)
- Pending alerts
- Quick stats (savings rate, runway, etc.)

### Tab 2: Budget
- Category breakdown with progress bars
- Subcategory drill-down
- Spending trends over time
- Bill calendar (recurring transactions)
- Budget vs actual comparison

### Tab 3: Investments
- Portfolio value over time
- Asset allocation (actual vs target)
- Individual holdings table
- Contribution tracker
- Rebalancing recommendations

### Tab 4: Goals
- Goal progress cards
- Emergency fund meter
- Savings rate trend
- Projected goal completion dates
- "What-if" sliders (save more → reach goal faster)

### Tab 5: Scenarios
- Interactive scenario runner
- Job loss planning
- Market crash simulation
- Inflation impact calculator
- Expense reduction planner

### Tab 6: Config
- Account connections
- Budget category settings
- Alert preferences
- Target allocation settings
- Data import/export

---

## Discord Alert Types

| Type | Severity | Trigger | Message Format |
|------|----------|---------|----------------|
| Budget Warning | ⚠️ Yellow | Category at 80% | "Dining Out: $240/$300 (80%) - $60 remaining" |
| Budget Exceeded | 🔴 Red | Category over 100% | "Shopping exceeded budget: $425/$350 (+$75)" |
| Large Transaction | 💰 Blue | Amount ≥ $500 | "Large transaction: $847.32 at Best Buy" |
| Portfolio Drift | 📊 Yellow | Allocation >5% off | "US Stocks drifted to 56% (target: 50%)" |
| Contribution Room | 💚 Green | Tax-advantaged space | "401k: $4,500 contribution room remaining in 2027" |
| Goal Milestone | 🎯 Green | Goal progress | "Emergency Fund: Reached 75% ($15k/$20k)" |
| Weekly Summary | 📈 Blue | Sunday 8am | Weekly spending summary + insights |

---

## Walmart Itemizer (Phase 1)

**Problem**: Walmart transactions combine groceries with non-groceries (electronics, household, etc.) into a single charge. Auto-categorization as "Groceries" is inaccurate.

**Solution**: Scrape itemized purchase history from Walmart account and split transactions by department.

### How It Works

```
Bank Transaction: $147.32 at WALMART (Dec 24)
                        ↓
        Walmart Scraper pulls itemized receipt
                        ↓
┌──────────────────────────────────────────────┐
│ Item                      Dept       Amount  │
├──────────────────────────────────────────────┤
│ Great Value Milk 1gal     Grocery     $3.47  │
│ Boneless Chicken Breast   Grocery    $12.99  │
│ Bananas 2lb               Grocery     $1.24  │
│ ... (more grocery items)                     │
│ USB-C Cable               Electronics $25.00 │
│ Paper Towels 6pk          Household  $12.99  │
└──────────────────────────────────────────────┘
                        ↓
        Auto-split into categories:
          • Groceries:   $98.47 (67%)
          • Household:   $23.85 (16%)
          • Electronics: $25.00 (17%)
```

### Technical Implementation

```go
// internal/walmart/scraper.go
type WalmartScraper struct {
    browser *rod.Browser  // Using rod (Go) or Playwright
}

func (w *WalmartScraper) Login(email, password string) error
func (w *WalmartScraper) GetPurchaseHistory(since time.Time) ([]Purchase, error)
func (w *WalmartScraper) GetReceiptItems(purchaseID string) ([]Item, error)
```

### Walmart Department → Category Mapping

| Walmart Department | Finance Category |
|-------------------|------------------|
| Grocery, Food, Beverages | Groceries |
| Household Essentials, Cleaning | Household (subcategory of Groceries) |
| Electronics, Tech | Shopping |
| Clothing, Apparel | Shopping |
| Home, Furniture | Shopping |
| Health, Pharmacy | Healthcare |
| Baby | Groceries or Shopping (configurable) |
| Pets | Groceries (pet food) or Shopping (toys) |
| Auto | Transportation |

### Security Considerations

- Walmart credentials stored locally in encrypted config
- Never transmitted to any server
- Support for 2FA (manual code entry or TOTP)
- Session tokens cached to minimize logins

### CLI Commands

```bash
finance walmart login          # Setup Walmart credentials
finance walmart sync           # Pull recent purchases
finance walmart match          # Match to bank transactions and split
finance walmart status         # Show sync status
```

### Limitations

- Walmart can change their website, breaking the scraper
- In-store purchases only appear if card is linked to account
- 2FA may require manual intervention
- Rate limiting may apply

---

## Amazon Itemizer (Phase 1)

**Problem**: Amazon transactions are notoriously hard to categorize - one order can include groceries (Whole Foods/Amazon Fresh), electronics, books, household items, and subscriptions all in one charge. Bank statements just show "AMAZON.COM" or "AMZN MKTP".

**Solution**: Scrape order history from Amazon account, match to bank transactions, and split by product category.

### How It Works

```
Bank Transaction: $234.67 at AMZN MKTP US (Dec 22)
                        ↓
        Amazon Scraper pulls order details
                        ↓
┌──────────────────────────────────────────────────┐
│ Order #112-3456789-0123456                       │
├──────────────────────────────────────────────────┤
│ Item                        Category     Amount  │
├──────────────────────────────────────────────────┤
│ Anker USB-C Hub             Electronics  $45.99  │
│ Protein Powder 2lb          Grocery      $29.99  │
│ Programming Book            Books        $39.99  │
│ Dish Soap 3-pack            Household    $12.99  │
│ HDMI Cable                  Electronics  $15.99  │
│ Coffee Beans 2lb            Grocery      $24.99  │
│ Tax                                      $11.73  │
│ Prime Delivery                           $0.00   │
│ ... (Subscribe & Save items)                     │
└──────────────────────────────────────────────────┘
                        ↓
        Auto-split into categories:
          • Electronics: $61.98 (26%)
          • Groceries:   $54.98 (23%)
          • Books:       $39.99 (17%)
          • Household:   $12.99 (6%)
          • Tax:         $11.73 (distributed proportionally)
```

### Additional Amazon Data Available

Amazon provides rich data we can extract:

| Data Point | Use Case |
|------------|----------|
| Order history | Match transactions by date/amount |
| Item categories | Auto-categorization |
| Subscribe & Save | Mark as recurring expense |
| Digital purchases | Separate from physical goods |
| Whole Foods orders | Tag as Groceries |
| Amazon Fresh | Tag as Groceries |
| Prime membership | Tag as Subscription |
| Kindle purchases | Tag as Entertainment/Books |
| Audible credits | Tag as Entertainment |
| AWS charges | Tag as Bills (if applicable) |

### Technical Implementation

```go
// internal/amazon/scraper.go
type AmazonScraper struct {
    browser *rod.Browser
}

func (a *AmazonScraper) Login(email, password string) error
func (a *AmazonScraper) GetOrders(since time.Time) ([]Order, error)
func (a *AmazonScraper) GetOrderItems(orderID string) ([]Item, error)
func (a *AmazonScraper) GetSubscriptions() ([]Subscription, error)  // Subscribe & Save
func (a *AmazonScraper) GetDigitalOrders() ([]DigitalOrder, error)  // Kindle, Audible, etc.
```

### Amazon Category → Finance Category Mapping

| Amazon Category | Finance Category |
|-----------------|------------------|
| Grocery & Gourmet Food | Groceries |
| Amazon Fresh, Whole Foods | Groceries |
| Electronics, Computers | Shopping (Electronics) |
| Books, Kindle | Entertainment or Shopping |
| Home & Kitchen | Shopping (Home) or Household |
| Health & Personal Care | Healthcare or Personal |
| Clothing, Shoes | Shopping (Clothes) |
| Subscribe & Save (consumables) | Groceries (recurring) |
| Prime Membership | Subscriptions |
| Digital Services | Subscriptions |
| Audible, Kindle Unlimited | Entertainment |

### Handling Amazon Complexities

**Multiple shipments per order:**
- One order can ship in multiple packages on different days
- Match by order total, not individual charges

**Partial refunds:**
- Track refunds and adjust category totals
- Alert if refund detected

**Gift cards:**
- Detect gift card purchases vs redemptions
- Track gift card balance if possible

**Subscribe & Save:**
- Flag as recurring
- Predict next charge date
- Track price changes

### CLI Commands

```bash
finance amazon login           # Setup Amazon credentials
finance amazon sync            # Pull recent orders
finance amazon match           # Match to bank transactions and split
finance amazon subscriptions   # List Subscribe & Save items
finance amazon status          # Show sync status
```

### Security Considerations

- Amazon credentials stored locally in encrypted config
- Never transmitted to any server
- Support for 2FA (OTP code entry)
- Session tokens cached with secure storage
- Option to use Amazon's official data export (slower but more reliable)

### Amazon Data Export Alternative

If scraping is unreliable, Amazon offers official data export:
1. Go to Amazon → Account → Download Your Data
2. Request "Retail Order History"
3. Import CSV into finance app

This is slower (can take days) but guaranteed to work.

### Limitations

- Amazon can change their website, breaking the scraper
- 2FA requires manual code entry
- Some digital purchases may not appear in order history
- Gift card transactions are complex to track
- Multiple Amazon accounts (different countries) need separate setup

---

## Implementation Phases

### Phase 0: Mock App (Current Data)
**Goal**: Working prototype with hardcoded/sample data
**Deliverables**:
- SQLite schema created
- Seed data from your actual numbers
- Basic CLI commands working
- Web dashboard skeleton with tabs
- No external integrations yet

### Phase 1: Core Tracking
**Goal**: Manual data entry and basic tracking
**Deliverables**:
- CSV import for bank/CC statements
- Transaction categorization (manual + rules)
- Budget tracking and alerts
- Net worth snapshots
- Discord webhook integration
- **Walmart Itemizer** - Scrape Walmart account for itemized receipts, auto-split transactions
- **Amazon Itemizer** - Scrape Amazon order history, split by product category, track Subscribe & Save

### Phase 2: Plaid Integration
**Goal**: Automatic transaction sync
**Deliverables**:
- Plaid Link setup (Chase, SoFi)
- Automatic daily sync
- Transaction deduplication
- Account balance tracking

### Phase 3: Investment Tracking
**Goal**: Full portfolio visibility
**Deliverables**:
- Manual holding entry
- CSV import for Voya/Betterment
- Asset allocation analysis
- Rebalancing recommendations
- Performance tracking

### Phase 4: Advisory Features
**Goal**: Intelligent recommendations
**Deliverables**:
- Scenario modeling engine
- Tax optimization suggestions
- Contribution recommendations
- Spending pattern analysis
- Income opportunity research

### Phase 5: Polish & Automation
**Goal**: Hands-off operation
**Deliverables**:
- Scheduled tasks (sync, alerts, reports)
- Dashboard visualizations complete
- Alert tuning and preferences
- Mobile-friendly web UI
- Backup and export

---

## Tech Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Backend | Go | Your existing expertise, fast, single binary |
| Database | SQLite | Local-first, no server needed, portable |
| CLI | Cobra | Standard Go CLI framework |
| Web UI | SvelteKit | Lightweight, fast, good DX |
| Charts | Chart.js | Simple, works everywhere |
| Scheduler | Built-in | Go's time/cron libraries |
| Plaid | plaid-go | Official SDK |
| Discord | Webhook | Simple HTTP POST |
| Walmart Scraper | rod (Go) | Headless browser automation for receipt scraping |
| Amazon Scraper | rod (Go) | Order history scraping with Subscribe & Save tracking |

### Directory Structure
```
finance-report/
├── cmd/
│   └── finance/          # CLI entry point
│       └── main.go
├── internal/
│   ├── db/               # SQLite operations
│   ├── plaid/            # Plaid integration
│   ├── walmart/          # Walmart receipt scraper
│   ├── amazon/           # Amazon order scraper
│   ├── budget/           # Budget logic
│   ├── invest/           # Investment logic
│   ├── alert/            # Alert engine
│   ├── scenario/         # Scenario modeling
│   └── discord/          # Discord notifications
├── web/                  # SvelteKit dashboard
│   ├── src/
│   │   ├── routes/
│   │   │   ├── +page.svelte       # Overview
│   │   │   ├── budget/
│   │   │   ├── investments/
│   │   │   ├── goals/
│   │   │   ├── scenarios/
│   │   │   └── config/
│   │   └── lib/
│   └── static/
├── data/
│   └── finance.db        # SQLite database
├── migrations/           # DB schema migrations
├── config.yaml           # User configuration
└── README.md
```

---

## Configuration File

```yaml
# config.yaml
user:
  name: "User"
  monthly_income: 6390

accounts:
  - name: Chase Checking
    type: checking
    institution: chase
    plaid_enabled: true
  - name: Chase Credit
    type: credit
    institution: chase
    plaid_enabled: true
  - name: SoFi Savings
    type: savings
    institution: sofi
    plaid_enabled: true
  - name: Voya 401k
    type: 401k
    institution: voya
    plaid_enabled: false
  - name: Betterment HSA
    type: hsa
    institution: betterment
    plaid_enabled: false
  - name: Betterment Roth
    type: roth_ira
    institution: betterment
    plaid_enabled: false

budget:
  categories:
    - name: Housing
      type: needs
      monthly: 400
      subcategories: [Rent, Utilities, Internet]
    - name: Transportation
      type: needs
      monthly: 200
      subcategories: [Gas, Insurance, Maintenance]
    - name: Groceries
      type: needs
      monthly: 400
      subcategories: [Food, Household]
    - name: Dining Out
      type: wants
      monthly: 200
      subcategories: [Restaurants, Coffee, Takeout]
    - name: Entertainment
      type: wants
      monthly: 150
      subcategories: [Streaming, Gaming, Movies]
    - name: Shopping
      type: wants
      monthly: 200
      subcategories: [Clothes, Electronics, Hobbies]
    # ... more categories

investments:
  target_allocation:
    us_stocks: 50
    international: 20
    growth: 15
    bonds: 10
    cash: 5
  rebalance_threshold: 5

alerts:
  large_transaction_threshold: 500
  budget_warning_percent: 80
  discord_webhook: "${DISCORD_WEBHOOK_URL}"

emergency_fund:
  target_months: 9  # Middle of 6-12 range
  monthly_expenses: 1722

goals:
  - name: Emergency Fund
    target: 15498  # 9 months * $1,722
    priority: 1
  - name: Max 401k
    target: 23500  # 2027 limit
    priority: 2
  - name: Max Roth IRA
    target: 7000   # 2027 limit
    priority: 3
  - name: House Down Payment
    target: 25000  # FHA-style down payment
    priority: 4
  - name: Double Robinhood
    target: 20000  # 2x estimated ~$10k current balance
    priority: 5
  - name: Travel Fund
    target: 5000   # Annual travel budget
    priority: 6
    recurring: yearly
```

---

## Resolved Questions

| Question | Answer |
|----------|--------|
| Plaid vs alternatives | Research alternatives, start with CSV |
| Historical data | Import full 2026 |
| Robinhood target | $20k (2x current ~$10k) |
| House down payment | $25k target |
| Travel fund | $5k annually |

## Remaining Questions (Clarify During Build)

1. **Voya/Betterment Access**: What export formats do these providers support?
2. **Robinhood Exact Balance**: Confirm exact amount for precise goal tracking
3. **Tax Situation**: State income tax rate? Tax-loss harvesting interest?
4. **House Timeline**: When do you want to have $25k saved?

---

## Next Steps

After approval:
1. Create SQLite schema
2. Seed with your current data
3. Build basic CLI skeleton
4. Create web dashboard skeleton with tabs
5. Implement budget tracking first
6. Add Discord alerts
7. Iterate from there

---

## Success Metrics

- [ ] Can answer "How much did I spend on X?" in <5 seconds
- [ ] Weekly review takes <10 minutes
- [ ] Get alerted within 1 hour of large transaction
- [ ] Portfolio drift alerts before manual check needed
- [ ] Clear view of financial health at any time
- [ ] Actionable recommendations, not just data
