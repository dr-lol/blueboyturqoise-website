# Personal Finance Setup

## Income

| Source | Amount | Frequency |
|--------|--------|-----------|
| Paycheck (net deposit) | $3,195 | Bi-weekly |

**Monthly net income**: ~$6,390 (after pre-tax deductions)

## Savings Breakdown

### Per Paycheck ($738 saved = 23.1% savings rate)

| Account | Amount | Type | Shows in Chase? |
|---------|--------|------|-----------------|
| 401k (employee) | $260 | Pre-tax deduction | No |
| 401k (employer match) | $260 | Employer contribution | No |
| HSA | $38 | Pre-tax deduction | No |
| Roth IRA (Betterment) | $290 | Post-tax transfer | Yes |
| Stocks (Robinhood) | $50 | Post-tax transfer | Yes |
| Savings | $100 | Post-tax transfer | Yes |

### Monthly Totals

| Category | Monthly | Annual |
|----------|---------|--------|
| **Employee contributions** | $1,476 | $17,712 |
| **Employer 401k match** | $520 | $6,240 |
| **Total savings** | $1,996 | $23,952 |

**Savings rates:**
- Employee only: **23.1%** ($1,476 / $6,390)
- Including match: **31.2%** ($1,996 / $6,390)

## Account Structure

### Chase Checking (Primary)
- **Purpose**: Bills, transfers, credit card payments
- **Inflows**: Payroll direct deposit ($3,195/check)
- **Outflows**:
  - Bill payments (utilities, subscriptions, etc.)
  - Credit card payoff (frequent)
  - Investment transfers (Roth IRA, Robinhood)
  - Savings transfers
  - Zelle/shared expenses

### Chase Credit Card
- **Purpose**: Day-to-day spending
- **Usage**: Groceries, dining, shopping, gas, entertainment
- **Payment**: Paid off frequently from Chase Checking

### Chase Savings
- **Purpose**: Short-term savings buffer
- **Inflows**: Part of $100/paycheck savings transfer

### Investment Accounts

| Account | Contribution | Frequency | Annual |
|---------|--------------|-----------|--------|
| Voya 401k | $260 + $260 match | Per paycheck | $13,520 |
| Betterment HSA | $38 | Per paycheck | $988 |
| Betterment Roth IRA | $290 | Per paycheck | $7,540 |
| Robinhood | $50 | Per paycheck | $1,300 |

## Transaction Flow

```
Gross Paycheck
    │
    ├── 401k ($260) ────────────► Voya 401k
    │   └── Match ($260) ───────► Voya 401k (employer)
    ├── HSA ($38) ──────────────► Betterment HSA
    │
    └── Net Deposit ($3,195) ───► Chase Checking
            │
            ├── Roth IRA ($290) ────► Betterment Roth IRA
            ├── Stocks ($50) ───────► Robinhood
            ├── Savings ($100) ─────► Chase/SoFi Savings
            ├── Bills & spending
            └── CC Payments ────────► Chase Credit Card

Chase Credit Card
    │
    └── Daily spending (groceries, dining, shopping, gas)
        Paid off frequently from Chase Checking
```

## Budget Considerations

- **CC Payment** transactions are transfers, not spending (excluded from budget)
- **Shared Expenses** are split costs (excluded from budget)
- **Investment transfers** are savings, not spending
- Credit card charges = actual spending categories
- Checking debits for bills = needs category spending

## Liabilities

| Debt | Balance | Payment | Remaining |
|------|---------|---------|-----------|
| Car Loan | $18,116 | $503/month | ~36 months |

## Data Sources

- Chase Checking: PDF statements imported
- Chase Credit Card: PDF statements imported
- SoFi Savings: PDF statements imported
- Pre-tax deductions: Manual config (not in bank statements)
- Investment accounts: Manual entry / API integration (future)
