# Calculator App

A full-stack calculator with a Go REST API backend and a React + TypeScript frontend. Supports addition, subtraction, multiplication, division, exponentiation, square root, and percentage.

## Tech stack

| Layer            | Stack                                          |
| ---------------- | ---------------------------------------------- |
| Backend          | Go (standard library `net/http`, no framework) |
| Frontend         | React + TypeScript, Vite                       |
| Backend tests    | Go's built-in `testing` package                |
| Frontend tests   | Vitest + React Testing Library                 |
| Containerization | Docker (multi-stage builds for both services)  |

## Project structure

```
calculator-app/
├── backend/
│   ├── cmd/server/           # entrypoint
│   ├── internal/
│   │   ├── calculator/       # pure arithmetic logic (no HTTP knowledge)
│   │   ├── handler/          # HTTP layer — decodes requests, calls calculator, encodes responses
│   │   └── middleware/       # CORS, request logging
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/               # typed fetch client
│   │   ├── components/        # container + presentational React components
│   │   ├── config/            # environment-derived config
│   │   ├── constants/         # fixed domain data
│   │   ├── hooks/              # useCalculator — all business logic and state
│   │   ├── types/              # all TS types/interfaces — API contracts, hook & component props
│   │   └── utils/               # pure validation helpers
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

---

## Prerequisites

- **Go** 1.22+ — https://go.dev/dl/
- **Node.js** 20+ and npm — https://nodejs.org/
- **Docker** (optional, for containerized runs) — https://www.docker.com/products/docker-desktop/

---

## Setup — Backend

```bash
cd backend
go run cmd/server/main.go
```

The API starts on **`http://localhost:8080`**.

Verify it's running:

```bash
curl -X POST localhost:8080/apai/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":2,"b":3}'
# → {"result":8}
```

### Backend tests

```bash
cd backend
go test ./... -v            # run all tests
go test ./... -cover        # with coverage summary
go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out -o coverage.html
```

---

## Setup — Frontend

```bash
cd frontend
npm install
cp .env.example .env        # sets VITE_API_BASE_URL, defaults to http://localhost:8080
npm run dev
```

Open the URL Vite prints (typically `http://localhost:5173`). The backend must be running for calculations to work — CORS is already configured on the backend to allow this.

### Frontend tests

```bash
cd frontend
npm test                    # run once
npm run test:watch          # watch mode
npm run test:coverage       # with HTML + text coverage report (writes to coverage/)
```

Current coverage: 100% statements/functions/lines, 95% branches, across 50 tests.

---

## Setup — Docker

### Run everything together (recommended)

From the project root:

```bash
docker compose up --build
```

This builds both images and starts them together:

- Backend on `http://localhost:8080`
- Frontend on `http://localhost:3000`

`depends_on` ensures the backend container starts before the frontend, but doesn't wait for the backend app inside it to be ready to accept requests — in practice the backend is a single lightweight Go binary that starts almost instantly, so this hasn't been an issue in testing.

Stop everything with `Ctrl+C`, or `docker compose down` to also remove the containers.

### Run services individually

Each service also has its own standalone multi-stage Dockerfile (used internally by docker-compose, but usable directly too):

**Backend:**

```bash
cd backend
docker build -t calculator-backend .
docker run -p 8080:8080 calculator-backend
```

**Frontend:**

```bash
cd frontend
docker build -t calculator-frontend --build-arg VITE_API_BASE_URL=http://localhost:8080 .
docker run -p 3000:80 calculator-frontend
```

> **Note:** `VITE_API_BASE_URL` is compiled into the frontend's JS bundle at _build_ time, not read at container start — so changing the backend's address means rebuilding the frontend image (or re-running `docker compose up --build`), not just restarting the container with a different value. In `docker-compose.yml`, this is set to `http://localhost:8080` rather than a Docker-internal service name, because the fetch call happens in the browser after the JS has already loaded — it needs an address the browser (running on your host machine, not inside the Docker network) can reach.

---

## API Documentation

### `POST /api/calculate`

**Request body:**

```json
{
  "operation": "add",
  "a": 5,
  "b": 3
}
```

| Field       | Type   | Required                   | Notes                                                                          |
| ----------- | ------ | -------------------------- | ------------------------------------------------------------------------------ |
| `operation` | string | yes                        | one of: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage` |
| `a`         | number | yes                        |                                                                                |
| `b`         | number | only for binary operations | ignored for `sqrt`                                                             |

**Success response — `200 OK`:**

```json
{ "result": 8 }
```

**Error response — `400 Bad Request`:**

```json
{ "error": "division by zero" }
```

### Examples

**Addition:**

```bash
curl -X POST localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":5,"b":3}'
# {"result":8}
```

**Division by zero (error case):**

```bash
curl -X POST localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":5,"b":0}'
# 400 {"error":"division by zero"}
```

**Square root (unary — `b` omitted):**

```bash
curl -X POST localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":9}'
# {"result":3}
```

**Negative square root (error case):**

```bash
curl -X POST localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":-4}'
# 400 {"error":"cannot take square root of a negative number"}
```

**Percentage:**

```bash
curl -X POST localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"percentage","a":50,"b":200}'
# {"result":25}
```

---

## Design Decisions

### Backend: separating pure logic from HTTP

`internal/calculator` contains only arithmetic functions — it has zero knowledge of HTTP, JSON, or status codes. `internal/handler` is the only layer that translates between the outside world (requests/responses) and that logic. This means the calculator logic could be reused unchanged behind a CLI, a gRPC service, or a different HTTP framework, and it can be unit tested with no server running at all.

### Backend: errors as values, not exceptions

Go has no exceptions. Functions that can fail (`Divide`, `Sqrt`, `Percentage`) return `(result, error)`, and the package exposes **sentinel errors** (`ErrDivisionByZero`, `ErrNegativeSqrt`, `ErrUnknownOperation`) rather than relying on error message strings. The handler layer checks these with `errors.Is(...)` to decide which HTTP status to return — this stays correct even if error message text changes later.

### Backend: middleware composition

`internal/middleware` provides `CORS`, `Logger`, and a `Chain` helper to compose them, applied once in `main.go`. It demonstrates a pattern that scales cleanly if auth, rate limiting, or request tracing were added later, without needing to restructure how middleware is wired into the router.

### Backend: multi-stage Docker build

The Dockerfile compiles the Go binary in a full `golang:alpine` image, then copies only the resulting static binary into a bare `alpine` image for the final stage. Go's static compilation means no runtime dependencies are needed, so the final image is ~15-20MB instead of 300MB+.

### Frontend: container/presentational split

`components/Calculator/Calculator.tsx` is a thin container — it calls `useCalculator()` and passes the result to `CalculatorView.tsx` as props, nothing else. All state and business rules (current operation, input values, validation, the API call) live in the `useCalculator` hook, not the container. This mirrors the backend's separation: the hook is the "pure logic" layer, the components are the "delivery mechanism" layer, and each is independently testable.

### Frontend: `types/` vs `constants/` vs `config/`

Three folders were deliberately kept distinct rather than merged into one "shared" file:

- **`types/`** — every type/interface in the app: API contract shapes (`Operation`, `CalculateRequest`, `CalculateResponse`), the hook's return type (`UseCalculatorResult`), and every component's prop interface (`CalculatorViewProps`, `OperandInputsProps`, etc.). Centralizing these means any shape in the app can be found in one file rather than hunting through individual component/hook files, and it makes it obvious at a glance when two components share (or should share) a shape. All of it is erased at compile time — none of it exists in the compiled JS.
- **`constants/`** — fixed domain data (`ALL_OPERATIONS`, `OPERATION_LABELS`) that's identical in every environment and actually exists as values at runtime
- **`config/`** — values sourced from the environment (`API_BASE_URL` via `import.meta.env`) that legitimately differ between local dev, Docker, and any future deployment

### Frontend: API layer error handling

`api/calculator.ts` distinguishes two failure modes with different types: an `ApiError` class for "the server responded but rejected the request" (e.g. division by zero — carries the backend's actual status code and message), versus a plain `Error` for "the request never reached the server" (offline, backend down, CORS failure). This lets the UI show accurate messaging rather than a single generic "something went wrong."

The API client also supports request cancellation via `AbortController`, wired through `useCalculator` — if a user submits a new calculation before a previous request resolves, the stale request is cancelled rather than potentially overwriting the result with an out-of-order response.

### Frontend: client-side validation as a courtesy, not the source of truth

`utils/validation.ts` catches obviously invalid input (empty fields, non-numeric strings) before a network call is made, for instant feedback. The backend still independently validates and is the actual authority — the frontend check exists to save a round trip, not to replace backend validation.

---

## Testing summary

| Layer    | Tool                           | Coverage                                                                                         |
| -------- | ------------------------------ | ------------------------------------------------------------------------------------------------ |
| Backend  | Go `testing` + `httptest`      | calculator logic, HTTP handler, middleware — success and error paths                             |
| Frontend | Vitest + React Testing Library | 50 tests across validation, API client, hook, and all components (100% stmt/fn/line, 95% branch) |

---
