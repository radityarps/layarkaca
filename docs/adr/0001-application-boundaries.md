# One Go monolith in an app-scoped monorepo

Keep the backend and eventual frontend in sibling directories so they can evolve together without sharing a build. Deploy one backend: reservations, inventory and payments need coordinated changes, not independently deployed services. Use Clean Architecture to keep business rules testable without an HTTP server or database.

`cmd/api` wires dependencies. Inside `internal/`, use `domain` for rules, `usecase` for workflows and the narrow interfaces they consume, and `adapter` for HTTP, PostgreSQL and simulated payments. Dependencies point inward: neither domain nor use cases import adapters. Add packages when their first behavior lands; do not create a repository interface per table.
