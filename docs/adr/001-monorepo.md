# ADR-001: Monorepo

**Status:** Accepted

**Context:** ArenaForge has a Go backend and React frontend that share types, build tooling, and deployment. The team is 2-3 developers.

**Decision:** Use a monorepo with pnpm workspaces for JS and Go modules in `apps/api`. Split to dedicated repos only when independent deploy cadence is required.

**Consequences:** Simplified dependency management, atomic commits across frontend and backend, single CI pipeline. Trade-off: larger clone size over time.
