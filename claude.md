# Claude Context - Finance Agent

Last updated: 2026-12-28

## About This Project

**Finance Agent** - A local-first personal finance tracking and advisory system.

**Status:** Active development, managed by AI agent team

---

## Agent Team Management

This project is managed by an AI agent team. See `.agents/` for full details.

### Two Agent Systems

| System | Purpose | Key File |
|--------|---------|----------|
| **Development Team** | Builds the app | `AGENTS.md` |
| **Financial Analyst** | Analyzes financial data | `ANALYST.md` |

### Development Team Files

| File | Purpose |
|------|---------|
| `.agents/AGENTS.md` | Agent roles, rules, approval matrix |
| `.agents/BACKLOG.md` | Prioritized work items (PM-owned) |
| `.agents/STATUS.md` | Current work in progress |
| `.agents/DECISIONS.md` | Architecture decision log |

### Financial Analyst Files

| File | Purpose |
|------|---------|
| `.agents/ANALYST.md` | Analyst role, triggers, analysis categories |
| `.agents/FINDINGS.md` | Analysis reports and warnings |

### Key Rules

1. **No implementation without prioritization** - Work must be in BACKLOG.md
2. **New features require user approval** - Tagged `@user-review-needed` in STATUS.md
3. **Bug fixes < 50 lines auto-approved** - Still require code review
4. **Continuous flow** - No sprints, work top priority items

### User Preferences (Hardcoded in Insights)

- 401k: Contribute to 6% match only, not max
- Car loan: 0% interest, minimum payments preferred
- Emergency fund excess: Counts toward House/Travel (shared SoFi account)
- Groceries: May include Walmart gifts, don't flag as overspend

---

## Project Structure

```
finance-report/
├── .agents/              # Agent team management
│   ├── AGENTS.md         # Roles and rules
│   ├── BACKLOG.md        # Prioritized work
│   ├── STATUS.md         # Current progress
│   ├── DECISIONS.md      # Architecture decisions
│   └── templates/        # Request templates
├── cmd/api/              # HTTP API server (Go)
│   └── main.go
├── cmd/finance/          # CLI entry point (Go)
│   └── main.go
├── internal/             # Go packages
│   └── db/               # SQLite database operations
│       ├── db.go         # Connection & migrations
│       ├── models.go     # Data models
│       ├── queries.go    # Query functions
│       └── migrations/   # SQL migration files
├── web/                  # SvelteKit dashboard
│   └── src/routes/
│       ├── +page.svelte       # Overview tab
│       ├── budget/            # Budget tab
│       ├── trends/            # Trends tab
│       ├── investments/       # Investments tab
│       ├── goals/             # Goals tab
│       ├── insights/          # Insights tab (NEW)
│       └── config/            # Config tab
├── data/
│   └── finance.db        # SQLite database
├── migrations/           # Schema migrations
├── PLAN.md               # Detailed implementation plan
└── CLAUDE.md             # This file
```

---

## Tech Stack

- **Backend:** Go
- **Database:** SQLite (modernc.org/sqlite - pure Go)
- **CLI:** Cobra
- **Web UI:** SvelteKit + Tailwind CSS

---

## Running the Project

### CLI

```bash
cd finance-report
go build -o finance.exe ./cmd/finance
./finance.exe budget      # View budget status
./finance.exe goals       # View goals progress
./finance.exe invest      # View portfolio
./finance.exe accounts    # View account balances
./finance.exe scenario job-loss   # Run scenario
```

### Web Dashboard

```bash
cd finance-report/web
npm install
npm run dev
# Open http://localhost:5173
```

---

## Implementation Phases

- [x] **Phase 0:** Mock app with sample data
- [ ] **Phase 1:** CSV import, manual categorization
- [ ] **Phase 2:** Plaid/Teller integration
- [ ] **Phase 3:** Investment tracking
- [ ] **Phase 4:** Advisory features
- [ ] **Phase 5:** Automation & polish

See PLAN.md for full details.

---

## Key Features (Phase 0)

### CLI Commands
- `finance budget` - Monthly spending by category
- `finance goals` - Goal progress tracking
- `finance invest` - Portfolio & allocation
- `finance accounts` - Account balances
- `finance alerts` - Pending alerts
- `finance scenario [name]` - Risk scenarios

### Web Dashboard Tabs
- **Overview** - Net worth, spending, goals, alerts
- **Budget** - Category breakdown with progress bars
- **Trends** - Spending over time by category
- **Investments** - Allocation vs target, holdings
- **Goals** - Progress cards with projections
- **Insights** - Health score, recommendations, opportunities
- **Config** - Settings and integrations

---

## User Financial Profile

| Attribute | Value |
|-----------|-------|
| Monthly income | $6,390 |
| Monthly needs | $1,722 |
| Risk tolerance | Aggressive |
| Emergency fund target | 9 months |

### Goals
1. Emergency Fund: $15,498
2. Max 401k 2027: $23,500
3. Max Roth IRA 2027: $7,000
4. House Down Payment: $25,000
5. Double Robinhood: $20,000
6. Travel Fund: $5,000/year

---

## Development Notes

- Database auto-initializes on first CLI run
- Migrations are embedded in the Go binary
- Web dashboard uses mock data (Phase 0)
- Future phases will connect CLI and web to same SQLite DB
