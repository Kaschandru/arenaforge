# ADR-005: Dependency Injection

**Status:** Accepted

**Decision:** Manual DI via a `Container` struct in `infra/di/container.go`. No DI framework (Wire, Dig, fx). The container is the single composition root.

**Consequences:** All wiring is explicit and readable. Adding a new dependency requires updating `container.go`. No magic, no reflection, no code generation. Go's compile-time checks catch missing dependencies immediately.
