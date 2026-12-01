# Use Docker Compose for local development and integration tests

Run the Go monolith and PostgreSQL as separate services in one Compose project. This keeps database behavior and Go versions reproducible across developer machines without requiring native installations. It adds a Docker dependency but avoids mixing host-specific setup with the SQL and concurrency exercises. This decision does not prescribe a production deployment platform.

## Implementation contract (milestone 1)

- Build the backend from the module with a multi-stage Dockerfile; pin Go and PostgreSQL image versions. Listen on the container network interface and publish only the API to host loopback at port 8080. Connect to PostgreSQL via its service name, not localhost. Do not publish the database port by default.
- Wait for database readiness, run versioned migrations, and document an explicit repeatable development seed. A fresh checkout with Docker Compose and documented local configuration must be able to serve the seeded schedule without host Go or PostgreSQL. Keep credentials out of images, source control and shared Postman values.
- Keep development data in a named volume across restarts. Run integration tests against a separate disposable Compose project/database and volume. Document start, migrate, seed, test and stop commands; identify volume deletion as destructive, never part of ordinary shutdown.
- Verify API reachability from host Postman, restart persistence, and clean setup from an empty test volume. Run contention tests using independent connections to real PostgreSQL, not parallel Postman clicks.
