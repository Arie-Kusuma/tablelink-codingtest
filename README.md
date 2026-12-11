# Tablelink Service

A Go backend service built on Clean Architecture with `gontainer` dependency injection, Fiber (HTTP/REST), PostgreSQL (`sqlx` + Squirrel), and Redis (`gocache` / `go-redis`). It also includes initial scaffolding for gRPC server lifecycle management.

---

## Architecture & Code Structure

This project follows a strict layered Clean Architecture (`adapter -> application -> domain`) coordinated by `bootstrap` and supported by `internal/pkg`:

```
.
├── main.go                          # Minimal entrypoint delegating to Cobra CLI
├── cmd/
│   ├── cmd.go                       # Root Cobra command & subcommand registration
│   └── service.go                   # `service` (svc) & `migrate` CLI commands + golog setup
├── config/
│   ├── model.go                     # Viper-backed Config structs & env binding
│   └── model_test.go
├── config.yaml                      # Local configuration file
├── Makefile                         # Build, test, coverage, mockgen, and dev tasks
├── Dockerfile / docker-compose*.yml # Container & deployment definitions
└── internal/
    ├── domain/                      # Core business entities, constants, errors, & repo interfaces
    │   ├── auth/                    # Access models, auth errors, Auth cache repo interface (+ mocks)
    │   ├── auditlog/                # Audit log domain model, errors, repo interface (+ mocks)
    │   ├── master/                  # Master aggregates (User) & user sub-package (+ mocks)
    │   └── shared/                  # Shared constants, base entity.Entity, UUID identity
    ├── application/                 # Use cases, DTOs, and transport handlers
    │   ├── api.go                   # Container Startup hook registering HTTP routes
    │   ├── api/                     # Transport handlers (health_check.go, auth.go, user.go)
    │   ├── model/                   # Request/Response DTOs (auth.go, user.go)
    │   └── service/                 # Business logic services (auth.go, user.go) + mocks
    ├── adapter/                     # Infrastructure & delivery implementations
    │   ├── rest/                    # Fiber HTTP server wrapper (fiber.go) & error_mapper.go
    │   ├── sgrpc/                   # gRPC server wrapper (sgrpc.go) & tests (sgrpc_test.go)
    │   └── repository/
    │       ├── sqlx.go / cache.go   # PostgreSQL (sqlx) & Redis connection adapters
    │       ├── migration.go         # SQL migration runner (sql-migrate)
    │       ├── sqlx/                # SQL repository implementations & Squirrel queriers
    │       └── cache/               # Redis cache repository implementation
    ├── bootstrap/                   # Dependency injection wiring (gontainer) & graceful shutdown
    │   ├── adapter.go               # Registers DB, cache, repositories, queriers, REST server
    │   ├── application.go           # Registers services, handlers, middleware, & API router
    │   └── bootstrap.go             # Container startup, HTTP listener, signal handling, shutdown
    └── pkg/                         # Cross-cutting framework helpers
        ├── crypto/                  # AES-256 helpers
        ├── custommiddleware/        # Fiber auth, JWT, rate-limiter, logging, recovery, error handler
        ├── datetimeformat/          # Date/time parsing & formatting utilities
        ├── formatter/               # Standard JSON response envelope & status codes
        ├── regex/                   # Shared regex constants
        ├── sanitizer/               # Input sanitizers (email)
        └── validator/               # go-playground/validator wrapper & ErrorMap (+ mocks)
```

### Layer Responsibilities & Dependency Rules

1. **`internal/domain/`**
   - Framework-agnostic core: domain entities (`master.User`, `entity.Entity`), UUIDv7/v4 identity (`identity.ID`), domain errors, and repository interfaces (`user.Repository`, `auth.Repository`).
   - Contains `//go:generate mockgen` directives alongside interfaces.
2. **`internal/application/`**
   - **`service/`**: Implements use cases (`service.Auth`, `service.User`) by orchestrating domain models, repositories, Redis cache, and configuration.
   - **`model/`**: Transport request/response DTOs with validation struct tags.
   - **`api/` & `api.go`**: Delivery layer binding routes (`/ping`, `/ready`, `/version`, `/v1/login`, `/v1/users`) to handlers and middleware.
3. **`internal/adapter/`**
   - **`rest/`**: Configures Fiber (`ReadTimeout`, `WriteTimeout`, `recover`, `requestid`, TDR logging, CORS) and maps domain errors to HTTP statuses & service status codes via `CodeMap` and `StatusMap` in `error_mapper.go`.
   - **`sgrpc/`**: Provides `Grpc` (`Startup()`, `Listen()`, `Shutdown()`) wrapping `*grpc.Server` with keepalive, reflection, panic recovery, trace ID propagation, and TDR logging interceptors.
   - **`repository/`**: Implements domain repository interfaces using `sqlx` + Squirrel (`sqlx/querier/`) and Redis (`cache/`).
4. **`internal/bootstrap/` (DI & Lifecycle)**
   - Uses `github.com/runsystemid/gontainer` to register services by string key (e.g., `"userService"`, `"userRepository"`, `"fiber"`) and resolve dependencies via `inject:"..."` struct tags.
   - `appContainer.Ready()` invokes `Startup() error` hooks in registration order; `appContainer.Shutdown()` runs `Shutdown() error` cleanly on `SIGINT`/`SIGTERM`.

### Role-Based Access Control: Bitwise Validation vs. Database Read Validation

In `internal/domain/auth/access.go` and `internal/pkg/custommiddleware/auth.go`, role and module permissions are modeled as `uint64` bitmasks (`GroupCategoryAccess` and `Access`, composed into `USER_ACCESS`, `ADMIN_ACCESS`, and `SUPER_USER_ACCESS`) and embedded in JWT claims (`role`, `access`, `admin_access`).

Using **bitwise validation** (`(g & access) == access` in `HasAccess`) rather than **database read validation** on every request is a stronger fit for this architecture:

- **O(1) in-memory check, zero DB round-trips**: Authorization executes as a single bitwise operation on verified JWT claims rather than querying PostgreSQL role/permission tables on every incoming HTTP or gRPC call.
- **Lower latency & reduced DB load**: Eliminates repetitive `SELECT`/`JOIN` queries and connection-pool pressure on hot paths.
- **Compact & composable permissions**: Up to 64 granular permissions pack into a single `uint64` value and combine cleanly via bitwise OR (`|`) without maintaining multi-table RBAC joins for routine authorization checks.
- **Stateless horizontal scaling**: Middleware/interceptors can authorize requests locally without external I/O (with Redis/short-lived access tokens handling revocation when needed).

---

## Example .env

```
PASSWORD_SECRET=changeme
SIGNATURE_SECRET=pQkcGZIbWCVybJd0okZ5Bs2G1ioHF3xATmvEGEUCO4CrPwgJR1Jiu77WxlU0mlPK

DATABASE_HOST="127.0.0.1"
DATABASE_PORT="54321"
DATABASE_USER="postgres"
DATABASE_PASSWORD="password"
DATABASE_NAME="coding-test"


REDIS_ADDRESS="127.0.0.1"
REDIS_PASSWORD="password"

JWT_SECRET=change_me_in_production
BASIC_AUTHS=user2:password2,seed:changemeinprod
INTERNAL_API_KEY=changemeinprod

```

## Getting Started

### Prerequisites
- Go `1.26+`
- PostgreSQL & Redis (or use `docker-compose.yml`)
- `mockgen` (`make install`) for regenerating mocks

### Common Commands

```bash
# Install mockgen and tidy dependencies
make install

# Build binary (runs go generate + compiles to ./bin/main)
make build

# Run database migrations
make migrate

# Run the HTTP service
make run

# Run tests with coverage check (default minimum 20%)
make test
make coverage
```

---

## 120-Minute Time-Box Note & Known Gaps

Expecting a full production-grade Clean Architecture service—with PostgreSQL + Redis caching, JWT/API-key/rate-limit middleware, gRPC codegen + interceptors, complete User/Auth endpoints, and comprehensive test coverage—within a **120-minute** coding-test window is impractical. Within 120 minutes, most of the time goes into setting up or adapting the multi-layer architecture, DI wiring, database/cache plumbing, and transport scaffolding rather than finishing every endpoint and test suite.

As a result, while the Clean Architecture skeleton and DI wiring are well structured, the current implementation has three main gaps:

### 1. Lack of Automated Tests
- Only **9 test files** exist across the entire repository (`config`, `internal/adapter/rest`, `internal/adapter/sgrpc`, `internal/domain/auth`, `internal/pkg/datetimeformat`, `internal/pkg/formatter`, `internal/pkg/sanitizer`, `internal/pkg/validator`).
- Critical business and infrastructure layers have **zero tests**, even though `mockgen` mocks have already been generated under `mocks/` (setting up service/handler/repository/sqlmock test suites was not feasible within 120 minutes):
  - `internal/application/service/` (`Auth` and `User` services have no `*_test.go`)
  - `internal/application/api/` (no handler or route tests)
  - `internal/adapter/repository/sqlx/`, `querier/`, and `cache/` (no DB/SQL/cache tests)
  - `internal/pkg/custommiddleware/` (no tests for JWT/API-key auth, rate limiters, error mapping, or logging)
  - `internal/bootstrap/` (no DI container wiring/startup verification test)

### 2. Incomplete gRPC Implementation
- `internal/adapter/sgrpc/sgrpc.go` provides the `*grpc.Server` lifecycle adapter (`Startup`, `Listen`, `Shutdown`, reflection, recovery, trace ID, and TDR logging interceptors), tested in `internal/adapter/sgrpc/sgrpc_test.go`.
- However, migrating from Fiber to full gRPC within the 120-minute constraint was not completed:
  - **No `.proto` contracts or generated stubs**: There are no `.proto` files or `*_grpc.pb.go` service/message definitions.
  - **Handlers & middleware are coupled to Fiber**: `internal/application/api/` (`HealthCheckHandler`, `AuthHandler`, `UserHandler`) and `internal/pkg/custommiddleware/` (`AuthMiddleware`, `ErrorHandler`, `Log`) depend directly on `*fiber.Ctx` / `fiber.Handler` rather than gRPC service interfaces and `grpc.UnaryServerInterceptor`.
  - **No gRPC error mapper**: Domain errors in `internal/adapter/rest/error_mapper.go` are mapped only to Fiber HTTP status codes, not `google.golang.org/grpc/codes`.
  - **Bootstrap & config not wired**: `internal/bootstrap/adapter.go` and `internal/bootstrap/bootstrap.go` still register and start `"fiber"` (`rest.Fiber`) exclusively, and `config/model.go` does not define a `GrpcConfig` section yet.

### 3. Incomplete Endpoint & Feature Requirements
- **User API (`internal/application/api/user.go` & `internal/application/service/user.go`)**:
  - `Create`, `Get`, and `Update` handlers/service methods are commented out; `CreateBulk`, `UpdateBulk`, and `Delete` are commented placeholders in `UserAPI`.
  - Only `GET /v1/users` (`List`) is active, and it is currently registered **without** auth or rate-limiter middleware in `UserRoutes`.
  - `User.List` in `internal/application/service/user.go` initializes an empty `filter` map and ignores the `limit`, `offset`, and `search` arguments when calling `UserRepository.GetAll` and `UserRepository.Count`.
  - `User.RemoveUserGroup` is an empty stub returning `nil`.
- **Auth API (`internal/application/api/auth.go`)**:
  - `POST /v1/login` parses and validates `model.LoginRequest`, but the calls to `AuthService.Login` and `AuthService.GenerateToken` are commented out, so the endpoint returns an empty `model.LoginResponse{}`.
  - Token refresh and other authentication flows are not exposed.
