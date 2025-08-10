Helios is a production-friendly Go microservice that exposes a versioned REST API for task management, 
ships with an OpenAPI 3 spec, Prometheus metrics, structured logging, request correlation, graceful shutdown, 
and a pure-Go SQLite store for painless local and container builds. Run it locally with `make dev` or build a container with `docker build .`.

Quickstart: `go mod download && make dev`, then visit `http://localhost:8080/v1/health`, `http://localhost:8080/v1/tasks`, and `http://localhost:8080/metrics`. 
Update `openapi.yaml` and regenerate types with `make codegen` if you extend the API.
