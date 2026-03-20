# slush

[![CI](https://github.com/zoobz-io/slush/actions/workflows/ci.yml/badge.svg)](https://github.com/zoobz-io/slush/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/zoobz-io/slush/branch/main/graph/badge.svg)](https://codecov.io/gh/zoobz-io/slush)
[![Go Report Card](https://goreportcard.com/badge/github.com/zoobz-io/slush)](https://goreportcard.com/report/github.com/zoobz-io/slush)
[![CodeQL](https://github.com/zoobz-io/slush/actions/workflows/codeql.yml/badge.svg)](https://github.com/zoobz-io/slush/actions/workflows/codeql.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zoobz-io/slush.svg)](https://pkg.go.dev/github.com/zoobz-io/slush)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/zoobz-io/slush)](https://github.com/zoobz-io/slush)
[![Release](https://img.shields.io/github/v/release/zoobz-io/slush)](https://github.com/zoobz-io/slush/releases)

Services behind gates.

A type-safe service locator where every lookup passes through guards—composable access checks that validate context before returning the service.

## Guarded Lookup

```go
// Register with guards
slush.Register[Database](db).
    Guard(requirePermission("db:read"))

// Lookup validates context
db, err := slush.Use[Database](ctx)
if errors.Is(err, slush.ErrAccessDenied) {
    // Guard rejected the request
}
```

Guards are just functions: `func(context.Context) error`. Chain them, compose them, bring your own validation.

## Install

```bash
go get github.com/zoobz-io/slush
```

Requires Go 1.24+.

## Quick Start

```go
package main

import (
    "context"
    "errors"
    "log"

    "github.com/zoobz-io/slush"
)

// Define service contracts as interfaces
type Database interface {
    Query(ctx context.Context, sql string) ([]Row, error)
}

type Mailer interface {
    Send(ctx context.Context, to, subject, body string) error
}

func main() {
    // Create services (you own lifecycle)
    db := postgres.New(cfg.DatabaseURL)
    defer db.Close()

    mailer := sendgrid.New(cfg.APIKey)

    // Register by interface type, configure guards
    slush.Register[Database](db).
        Guard(requireRole("service"))

    slush.Register[Mailer](mailer).
        Guard(requireRole("service")).
        Guard(requirePermission("mailer:send"))

    // Start your server...
}

func handleRequest(ctx context.Context) error {
    // Context carries caller identity
    db, err := slush.Use[Database](ctx)
    if err != nil {
        return err // ErrNotFound or ErrAccessDenied
    }

    rows, err := db.Query(ctx, "SELECT ...")
    // ...
}

func requireRole(role string) slush.Guard {
    return func(ctx context.Context) error {
        if !hasRole(ctx, role) {
            return errors.New("missing role: " + role)
        }
        return nil
    }
}
```

## Capabilities

| Feature | Description |
|---------|-------------|
| `Register[T]` | Store service by interface type, returns handle for configuration |
| `Handle.Guard` | Add access checks, chainable |
| `Use[T]` | Retrieve service, runs all guards first |
| `Services()` | Enumerate registered services with sentinel metadata |
| capitan events | Emits on register, access, denied, not-found |

## Why slush?

- **Type-safe generics** — No `interface{}` casting at call sites
- **Guards are composable** — Chain checks fluently: `.Guard(a).Guard(b).Guard(c)`
- **Context flows through** — Guards receive request context for validation
- **You own lifecycle** — Register initialized services; slush just finds them
- **Enumerable registry** — `Services()` exposes FQDNs and sentinel metadata

## Cryptographic Guards with sctx

Combine slush with [sctx](https://github.com/zoobz-io/sctx) for cryptographically-verified service access:

```go
// Bootstrap: create sctx admin with your PKI
admin, _ := sctx.NewAdminService[AppMeta](privateKey, trustedCAs)

// Create a guard that requires specific permissions
dbGuard, _ := admin.CreateGuard(ctx, adminToken, "db:read", "db:write")

// Bridge sctx guard to slush guard
slush.Register[Database](db).
    Guard(func(ctx context.Context) error {
        token := sctx.TokenFromContext(ctx)
        return dbGuard.Validate(ctx, token)
    })

// In handlers: context carries the cryptographic token
// Guard validates signature + permissions before service access
db, err := slush.Use[Database](ctx)
```

The sctx guard validates:
- Token signature (proves possession of private key)
- Token expiry and replay protection
- Required permissions present in token's context

## Ecosystem

slush integrates with the zoobz-io toolkit:

- **[sentinel](https://github.com/zoobz-io/sentinel)** — `Services()` returns sentinel metadata for each registered implementation
- **[capitan](https://github.com/zoobz-io/capitan)** — Events emitted on `slush.registered`, `slush.accessed`, `slush.denied`, `slush.not_found`
- **[sctx](https://github.com/zoobz-io/sctx)** — Cryptographic context for guards that verify identity and permissions

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Run `make help` for available commands.

## License

MIT — see [LICENSE](LICENSE).
