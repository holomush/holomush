---
paths:
  - "**/*.go"
---

# Go Conventions

## Random numbers

Always use `crypto/rand`, never `math/rand`. For a pick from a slice, use a `crypto/rand` and `math/big` helper (`internal/naming.cryptoIntN(n)` is canonical).

## ULID generation

Two generators exist, and the choice matters for correctness:

| Use case | Generator | Why |
| --- | --- | --- |
| **Event IDs** (`eventbus.Event.ID`), session IDs | `core.NewULID()` | Identity and dedup key (set as `Nats-Msg-Id` for JetStream dedup, stable across rebuilds). Ordering is JetStream's per-stream `uint64` seq, **not** ULID lex order. |
| **Entity primary keys** (players, locations, characters, exits, objects, policies) | `idgen.New()` | Identity, not ordering. Fresh `crypto/rand` entropy per call. |

`eventbus.Event` is the single Event representation. Publication sites MUST construct it with `eventbus.NewEvent(...)`, which stamps the monotonic ULID through `core.NewULID()`. Never use a raw `eventbus.Event{}` literal, a hand-stamped `ID`, or `idgen.New()` for an event. Construction sites: `internal/world/outbox/wire.go` (`EnvelopeToEvent`), `internal/presence`, `internal/sysbroadcast`, and `emitCommandResponse` in `internal/grpc`.

The generator lives in `internal/ulidgen`, a leaf with no dependencies. `core.NewULID()` forwards to `ulidgen.New()`. Gateway code (`internal/web`, `internal/telnet`) calls `ulidgen.New()` directly, because INV-EVENTBUS-1 forbids an import of `internal/core`.

## Error handling

Use `oops` for structured errors: `oops.With(k, v).Wrap(err)`, `oops.Errorf(...)`, and `oops.Code("CODE").Wrap(err)` at boundaries. Log with `errutil.LogErrorContext`. Test with `errutil.AssertErrorCode` and `errutil.AssertErrorContext`.

**Method-value gotcha:** always call accessor methods with `()`, as in `decision.Reason()`. Without the parentheses Go makes a method value, and it compiles silently in `...any` parameters (`oops.With`, `slog`).

## Logging

| Requirement | Description |
| --- | --- |
| **MUST** use the context variants | `slog.InfoContext(ctx, …)`, `WarnContext`, `ErrorContext`, `DebugContext` and `errutil.LogErrorContext(ctx, …)` whenever a `context.Context` is in scope |
| **MUST NOT** drop the context | If a `ctx` is reachable (parameter, struct field, or derivable), thread it into the log call |
| **MAY** use the bare variants | Only when no `ctx` exists and one cannot reasonably be plumbed: `init`, `main`, bare goroutines, pure helpers |

Trace context lives on the `context.Context`, so a bare call orphans the log line. The reasons and the `sloglint` enforcement are in `.claude/rules/logging.md`.

## HTTP middleware

A wrapper of `http.ResponseWriter` MUST implement `http.Flusher` and `Unwrap()`. ConnectRPC streaming calls `Flush()` for each frame.

## License headers

| Requirement | Description |
| --- | --- |
| **MUST** include an SPDX header | `.go`, `.sh` and `.proto` files (Apache-2.0) |
| **MUST NOT** add one to generated files | Skip `*.pb.go` |

`mise run fmt` applies the headers through `license-eye`, and `mise run license:check` verifies them.

## Formatting

After an edit to an aligned `const`, `var` or `struct` block, run `mise run fmt`. Such an edit can pass `mise run build` and the unit tests and still fail `mise run fmt:check` in CI.
