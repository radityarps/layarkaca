# Layarkaca

A movie reservation service for learning backend engineering with Go, concurrency, and PostgreSQL. This repository is a scaffold, not a working booking service.

- [Product requirements and learning milestones](docs/PRD.md)
- [Domain language](GLOSSARY.md)
- [Docker Compose runtime decision](docs/adr/0003-docker-compose.md) (implementation starts in milestone 1)
- [HTTP endpoint inventory and Postman instructions](docs/http-api.md) · [Importable Postman collection](postman/layarkaca.postman_collection.json)
- Architecture decisions: [application boundaries](docs/adr/0001-application-boundaries.md) and [seat ownership](docs/adr/0002-seat-ownership.md)

`apps/backend/` is the Go module. A future frontend will be a sibling app, not part of the Go build. There is no frontend toolchain or database setup yet.

### Backend smoke check

With Go 1.22 or newer:

```sh
cd apps/backend
go test ./...
go run ./cmd/api
```

From another terminal, `curl -i http://localhost:8080/health` should return `200 OK` and `ok`. This is a process health check, not a database readiness check.
