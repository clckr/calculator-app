# --- Build stage ---
# Compile the Go binary in a full Go image, then discard everything except
# the resulting binary in the next stage. This keeps the final image small
# since it doesn't need the Go toolchain at runtime.
FROM golang:1.23-alpine AS build

WORKDIR /app

# Copy go.mod (and go.sum if present) first so Docker can cache the
# dependency layer separately from source code changes.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 produces a statically linked binary with no C library
# dependency, which is required for it to run on the minimal alpine base.
RUN CGO_ENABLED=0 GOOS=linux go build -o /calculator-backend ./cmd/server

# --- Run stage ---
FROM alpine:3.20

WORKDIR /app
COPY --from=build /calculator-backend .

EXPOSE 8080

CMD ["./calculator-backend"]