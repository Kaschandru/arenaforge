# ADR-002: Clean Architecture

**Status:** Accepted

**Decision:** Backend follows Hexagonal/Clean Architecture with four layers: Domain → Use Cases → Adapters → Infrastructure. Frontend follows feature-based Clean Architecture with types, services, hooks, and components per feature.

**Dependency Rule:** Dependencies point INWARD only. Domain knows nothing about use cases, adapters, or infra.

**Consequences:** Use cases are testable without HTTP or database. Adapters are swappable. Initial boilerplate is higher but pays off at scale.
