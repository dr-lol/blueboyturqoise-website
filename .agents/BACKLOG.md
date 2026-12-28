# Backlog - Finance Report

> Prioritized list of work items. Only PM adds/modifies items here.
> Developers may only work on items from this backlog.

**Last Updated**: 2026-12-28
**PM Review**: Initial backlog populated from PLAN.md phases

---

## Ready (Prioritized)

Items ready for development, in priority order.

| ID | Priority | Type | Title | Acceptance Criteria | Added |
|----|----------|------|-------|---------------------|-------|
| FEAT-015 | P2 | Feature | Weekly Summary | Sunday night digest: spending, budget status, goal progress (info channel). Needs scheduler. | 2026-12-28 |
| ENH-001 | P2 | Enhancement | Plaid integration review | Code review by Domain Reviewer, verify financial calculations | 2026-12-28 |
| BUG-001 | P2 | Bug | Verify Plaid transaction sign handling | Credit cards should show negative for debt | 2026-12-28 |
| ENH-002 | P3 | Enhancement | Add unit tests for pay period calculation | Test edge cases: dates before ref, boundary dates, different period lengths | 2026-12-28 |
| ENH-003 | P3 | Enhancement | Consistent error handling in alerts package | Align GetPayPeriodStart/GetPayPeriodEnd error handling, consider logging package | 2026-12-28 |
| ENH-004 | P3 | Enhancement | Add TEST_MODE support to budget alerts | Skip Discord sends when TEST_MODE=1 | 2026-12-28 |
| ENH-005 | P3 | Enhancement | Configurable bi-weekly budgets | Store in config table instead of hardcoded in budget.go | 2026-12-28 |

---

## Needs User Approval

New features and architecture changes requiring user sign-off before development.

| ID | Priority | Type | Title | Description | Added |
|----|----------|------|-------|-------------|-------|
| FEAT-004 | P2 | Feature | Amazon Itemizer | Scrape Amazon orders to split by product category | 2026-12-28 |
| FEAT-006 | P2 | Feature | Scenario Planning Engine | Job loss, market crash, inflation simulations | 2026-12-28 |
| FEAT-007 | P3 | Feature | Scheduled Automation | Daily sync, weekly reports, monthly summaries | 2026-12-28 |
| FEAT-008 | P3 | Feature | Mobile-Responsive UI | Dashboard works on phone screens | 2026-12-28 |

---

## In Progress

| ID | Type | Title | Assignee | Started | Notes |
|----|------|-------|----------|---------|-------|
| FEAT-001 | Feature | Plaid Integration | External Agent | 2026-12-28 | Separate agent implementing - needs review |

---

## Icebox

Lower priority items or ideas not yet fully specified.

| ID | Type | Title | Notes | Added |
|----|------|-------|-------|-------|
| ICE-001 | Enhancement | Additional retailers | Support for more stores (GameStop, Amazon, etc.) | 2026-12-28 |
| ICE-009 | Feature | Walmart manual itemizer | Manual entry or Claude.ai web agent integration for receipt splitting | 2026-12-28 |
| ICE-010 | Integration | Plaid for SoFi | Connect SoFi savings account via Plaid for balance/transfer alerts | 2026-12-28 |
| ICE-011 | Integration | Plaid for Robinhood | Connect Robinhood brokerage via Plaid for balance/milestone alerts | 2026-12-28 |
| ICE-002 | Feature | Export to PDF | Generate PDF reports for accountant | 2026-12-28 |
| ICE-003 | Feature | Mobile view | Responsive design for phone access | 2026-12-28 |
| ICE-004 | Feature | Income opportunity analysis | Skills monetization, passive income research | 2026-12-28 |
| ICE-005 | Feature | Voya/Betterment CSV import | Manual import for accounts without API | 2026-12-28 |
| ICE-006 | Feature | Tax-loss harvesting alerts | Detect harvesting opportunities | 2026-12-28 |
| ICE-007 | Enhancement | Bill calendar | Recurring transaction visualization | 2026-12-28 |
| ICE-008 | Feature | Natural language queries | "How much did I spend on dining?" | 2026-12-28 |

---

## Completed

| ID | Type | Title | Completed |
|----|------|-------|-----------|
| ENH-006 | Enhancement | Refactor alerts for two channels | 2026-12-28 |
| FEAT-009 | Feature | Large Transaction Alerts | 2026-12-28 |
| FEAT-010 | Feature | Low Balance Alerts | 2026-12-28 |
| FEAT-011 | Feature | Bill Payment Alerts | 2026-12-28 |
| FEAT-012 | Feature | Savings Transfer Alerts | 2026-12-28 |
| FEAT-013 | Feature | Goal Milestone Alerts | 2026-12-28 |
| FEAT-014 | Feature | Savings Milestone Alerts | 2026-12-28 |
| FEAT-005 | Feature | Budget Breach Notifications | 2026-12-28 |
| BUG-002 | Bug | Fix LOAN_PAYMENTS category mapping | 2026-12-28 |
| FEAT-001 | Feature | Insights tab | 2026-12-28 |
| — | Infrastructure | Agent team setup | 2026-12-28 |
| — | Phase 0 | Mock app with sample data | 2026-12 |
| — | Phase 0 | SQLite schema | 2026-12 |
| — | Phase 0 | Basic CLI commands | 2026-12 |
| — | Phase 0 | Web dashboard (6 tabs) | 2026-12 |
| — | Phase 0 | Budget tracking | 2026-12 |
| — | Phase 0 | Goal progress | 2026-12 |
| — | Phase 0 | Investment holdings view | 2026-12 |

---

## Rejected / Won't Do

| ID | Type | Title | Reason | Date |
|----|------|-------|--------|------|
| — | — | Max 401k recommendation | User contributes to match only | 2026-12-28 |
| — | — | Accelerate car payoff | 0% interest - minimum payments preferred | 2026-12-28 |
| FEAT-002 | Feature | CSV Import System | Chase exports PDFs, not CSV. PDF import already works. | 2026-12-28 |
| FEAT-003 | Feature | Walmart Itemizer (automated) | Walmart+ required for in-store history. Deferred to manual/Claude.ai approach. | 2026-12-28 |

---

## Phase Mapping (from PLAN.md)

| Phase | Status | Key Items |
|-------|--------|-----------|
| Phase 0: Mock App | Complete | SQLite, CLI, Dashboard skeleton |
| Phase 1: Core Tracking | Partial | CSV import, categorization, Walmart/Amazon itemizers |
| Phase 2: Plaid Integration | In Progress | Link, sync, mapping - being reviewed |
| Phase 3: Investment Tracking | Not Started | Manual entry, CSV import, allocation analysis |
| Phase 4: Advisory Features | Partial | Insights tab done; scenarios, tax optimization pending |
| Phase 5: Automation | Not Started | Scheduler, mobile UI, backup |

---

## ID Format

- `BUG-XXX` - Bug fixes
- `FEAT-XXX` - New features (requires user approval)
- `ENH-XXX` - Enhancements to existing features
- `ARCH-XXX` - Architecture changes (requires user approval)
- `ICE-XXX` - Icebox/ideas

---

## Priority Guidelines

| Priority | Criteria |
|----------|----------|
| P0 | Broken functionality, data integrity risk, security issue |
| P1 | Significantly impacts user workflow, high value |
| P2 | Improves experience, medium value, most bug fixes |
| P3 | Nice-to-have, polish, low urgency |
