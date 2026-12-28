# Architecture Decisions - Finance Report

> Log of significant technical decisions. Reviewed by Architect agent.

---

## Decision Log

### ADR-001: Local SQLite Database

**Date**: 2026-12 (project start)
**Status**: Accepted
**Context**: Need persistent storage for financial data
**Decision**: Use SQLite with modernc.org/sqlite (pure Go driver)
**Rationale**:
- Local-first, no external dependencies
- Single file, easy backup
- Pure Go = simple cross-compilation
**Consequences**: Limited concurrent write performance (acceptable for single-user)

---

### ADR-002: SvelteKit for Dashboard

**Date**: 2026-12 (project start)
**Status**: Accepted
**Context**: Need web UI for financial dashboard
**Decision**: SvelteKit + Tailwind CSS
**Rationale**:
- Fast development, minimal boilerplate
- Good DX with hot reload
- Tailwind for consistent styling
**Consequences**: Requires Node.js for development

---

### ADR-003: Separate API Server

**Date**: 2026-12
**Status**: Accepted
**Context**: Dashboard needs data from Go backend
**Decision**: Standalone HTTP API (`cmd/api/main.go`) serving JSON
**Rationale**:
- Clear separation of concerns
- API can be reused by CLI or other clients
- Simple CORS setup for local dev
**Consequences**: Two processes to run (API + SvelteKit dev server)

---

### ADR-004: Insights Calculations Server-Side

**Date**: 2026-12-28
**Status**: Accepted
**Context**: Health score and recommendations need data from multiple sources
**Decision**: Calculate all insights in Go API, return fully-computed JSON
**Rationale**:
- Single source of truth for calculations
- Frontend stays simple (display only)
- Easier to test logic
**Consequences**: API responses are larger, but reduces frontend complexity

---

### ADR-005: User Preferences in Insights Logic

**Date**: 2026-12-28
**Status**: Accepted
**Context**: Generic financial advice doesn't match user's actual strategy
**Decision**: Hardcode user-specific preferences into insights logic:
- 401k: contribute to match only, not max
- Car loan: 0% interest, minimum payments preferred
- Emergency fund excess: counts toward House/Travel goals (shared SoFi account)
- Groceries: may include Walmart gift purchases (don't flag as overspend)
**Rationale**:
- Personalized advice is more valuable than generic advice
- User's financial strategy is known and stable
**Consequences**: Logic is user-specific; would need refactoring for multi-user

---

## Pending Decisions

| Topic | Status | Notes |
|-------|--------|-------|
| — | *None pending* | — |

---

## Decision Template

```markdown
### ADR-XXX: Title

**Date**: YYYY-MM-DD
**Status**: Proposed | Accepted | Deprecated | Superseded
**Context**: What is the issue?
**Decision**: What was decided?
**Rationale**: Why this choice?
**Consequences**: What are the trade-offs?
```
