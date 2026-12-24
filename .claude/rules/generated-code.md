---
paths:
  - "api/proto/**"
  - "pkg/proto/**"
  - "buf.gen*.yaml"
  - "web/buf.gen.yaml"
  - "go.mod"
  - "web/package.json"
  - "web/src/lib/connect/**"
---

# Generated Code

Some generated output is committed. Regenerate it and commit it in the **same change**, or CI fails a stale-diff check. The `Lint` job and the `pr-prep` fast lane run `mise run proto:check` and `mise run web:generate:check`, which regenerate and fail on any modified or untracked stub.

| After a change to | Run | Commit |
| --- | --- | --- |
| `api/proto/**` schemas | `mise run proto && mise run web:generate` | `pkg/proto/**/*.pb.go`, `pkg/proto/**/*.connect.go` and the web `*_pb.ts` files |
| A Go generator module in `go.mod`: `google.golang.org/protobuf`, `connectrpc.com/connect` or `google.golang.org/grpc/cmd/protoc-gen-go-grpc` | `mise run proto` | `pkg/proto/**/*.pb.go`, `pkg/proto/**/*.connect.go` and `internal/eventbus/cursor/cursorv1/*.pb.go` |
| `@bufbuild/protoc-gen-es` in `web/package.json` | `mise run web:generate` | `web/src/lib/connect/**/*_pb.ts` |

The generators run on this machine. No plugin runs on the buf registry. The Go generators are `tool` entries of `go.mod`, and `buf.gen.yaml` runs them with `go tool`. The web generator is a devDependency of `web/package.json`. So `go.mod` and `web/package.json` hold the only pins. The module dependencies of `buf.yaml` still come from the buf registry when the local buf cache does not have them.

The header of each `*.pb.go` and `*_pb.ts` stub carries the generator version. The header of a `*.connect.go` stub does not. A Renovate bump that changes the output therefore fails that gate until the regenerated output is pushed to the bump pull request.

`mise run lint:proto` MUST pass after any proto change. Never edit a generated file by hand.

Each proto element needs a leading comment that is grounded in the Go code. The guide is `.claude/rules/proto-doc-comments.md`.
