# Financial Analyst Agent

> Separate from the development team. Analyzes actual financial data, not code.

---

## Overview

The Financial Analyst is a **consumer** of the finance app, not a builder. It reviews real financial data and provides insights, warnings, and recommendations.

```
┌─────────────────────────────────────────────────────────────┐
│                  FINANCIAL ANALYST FLOW                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│   ┌──────────┐    ┌──────────┐    ┌──────────────────────┐ │
│   │  Data    │───▶│ Analyst  │───▶│  FINDINGS.md         │ │
│   │  Change  │    │ Reviews  │    │  (warnings, advice)  │ │
│   └──────────┘    └──────────┘    └──────────────────────┘ │
│        │                                    │               │
│   (sync, import,                    ┌───────▼───────┐      │
│    month end)                       │ User Notified │      │
│                                     │ (if critical) │      │
│                                     └───────────────┘      │
└─────────────────────────────────────────────────────────────┘
```

---

## Agent Definition

### Financial Analyst

**Role**: Analyzes financial health, identifies issues, provides actionable advice.

**Responsibilities**:
- Monitor spending trends and flag anomalies
- Track goal progress and project completion dates
- Verify budget adherence over time
- Identify tax optimization opportunities
- Flag upcoming deadlines (contribution limits, etc.)
- Analyze investment allocation drift
- Detect unusual transactions

**Triggers**:
- After data sync (`/api/sync`)
- Monthly review (1st of month)
- On-demand request
- Significant balance change detected

**Outputs**:
- Updates to `FINDINGS.md`
- Critical alerts tagged `@user-review-needed` in `STATUS.md`
- Recommendations for Insights tab

---

## Analysis Categories

### 1. Budget Health
- Month-over-month spending trends
- Categories consistently over budget
- Seasonal patterns (holidays, etc.)
- Unusual spikes

### 2. Goal Tracking
- Progress vs. projected completion
- Goals at risk of missing target
- Contribution rate changes needed
- Goal priority alignment

### 3. Cash Flow
- Income stability
- Emergency fund adequacy
- Upcoming large expenses
- Savings rate trends

### 4. Tax Optimization
- Contribution limit tracking (401k, IRA, HSA)
- Year-end deadline reminders
- Tax-loss harvesting opportunities
- Deduction tracking

### 5. Investment Health
- Allocation drift from targets
- Rebalancing needs
- Concentration risk
- Performance vs. benchmarks

### 6. Debt Management
- Payoff timeline tracking
- Interest rate monitoring
- Refinance opportunities
- Debt-to-income ratio

---

## Alert Severity

| Severity | Meaning | Action | Examples |
|----------|---------|--------|----------|
| **Critical** | Immediate attention | Tag `@user-review-needed` | Overdraft risk, missed deadline |
| **Warning** | Review soon | Add to FINDINGS.md | Budget trending over, goal at risk |
| **Info** | FYI | Add to FINDINGS.md | Optimization opportunity |

---

## Review Schedule

| Trigger | Analysis Scope |
|---------|----------------|
| **After Sync** | Quick check - balance changes, anomalies |
| **Weekly** | Budget status, spending trends |
| **Monthly** | Full review - all categories |
| **Quarterly** | Investment rebalancing, goal projections |
| **Year-End** | Tax optimization, contribution limits |

---

## Output Format

### FINDINGS.md Entry

```markdown
## [DATE] Analysis Report

### Summary
- Overall health: Good / Needs Attention / Critical
- Key findings: X warnings, Y opportunities

### Critical Issues
(Items requiring immediate attention)

### Warnings
(Items to monitor)

### Opportunities
(Optimization suggestions)

### Trends
(Patterns observed)

### Recommendations
1. First action item
2. Second action item

---
```

---

## User Preferences (Context)

The Analyst should factor in these known user preferences:

| Preference | Detail |
|------------|--------|
| 401k strategy | Contribute to 6% match only, not max |
| Car loan | 0% interest - minimum payments preferred |
| Emergency fund | Excess counts toward House/Travel goals |
| Groceries | May include Walmart non-grocery items |
| Risk tolerance | Aggressive |
| Emergency target | 9 months of expenses |

---

## Integration with Dev Team

The Analyst may identify issues that require code changes:

```
Analyst finds issue → Files bug/enhancement → PM prioritizes → Dev team implements
```

Example:
- Analyst: "Savings rate calculation doesn't include employer match"
- Action: Create bug report using `.agents/templates/bug.md`
- Route to: PM for prioritization

---

## Handoff to Insights Tab

The Analyst's findings can feed into the app's Insights tab:

| Analyst Finding | Insights Tab Section |
|-----------------|---------------------|
| Goal at risk | Goal Assessments |
| Budget warning | Budget Warnings |
| Spending trend | Spending Trend |
| Optimization | Recommendations |
| Upcoming event | Opportunities |

This creates a feedback loop where the Analyst validates that the Insights tab is showing accurate, relevant information.
