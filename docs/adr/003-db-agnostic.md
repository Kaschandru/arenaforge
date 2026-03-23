# ADR-003: Database Agnosticism

**Status:** Accepted

**Decision:** Use a `Dialect` interface to abstract SQL differences. Use `jmoiron/sqlx` for DB-agnostic query execution. No ORM — raw SQL with type-safe mapping. PostgreSQL is the default; MySQL and SQLite are supported via dialect implementations.

**Consequences:** New databases require implementing the Dialect interface. Queries must avoid DB-specific syntax unless wrapped in dialect methods.
