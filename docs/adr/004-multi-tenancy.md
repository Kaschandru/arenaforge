# ADR-004: Multi-Tenancy

**Status:** Accepted

**Decision:** Support both shared (single DB, row-level tenant isolation) and dedicated (separate DB per tenant) modes. Shared mode uses `tenant_id` column on every table. Dedicated mode uses the DI container to resolve a per-tenant DB connection.

**Consequences:** Every query MUST include `tenant_id`. The repository layer enforces this — use cases never construct SQL directly.
