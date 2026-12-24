---
paths:
  - "api/proto/**"
  - "pkg/proto/**"
  - "buf.gen*.yaml"
  - "web/buf.gen.yaml"
  - "mise.toml"
  - "go.mod"
  - "web/package.json"
  - "web/src/lib/connect/**"
---

# Generated Code

Some generated output is committed. Regenerate it and commit it in the **same change**, or CI fails a stale-diff check. The `Lint` job and the `pr-prep` fast lane run `mise run proto:check` and `mise run web:generate:check`, which regenerate and fail on any modified or untracked stub.

| After a change to | Run | Commit |
| --- | --- | --- |
| `api/proto/**` schemas | `mise run proto && mise run web:generate` | `pkg/proto/**/*.pb.go`, `pkg/proto/**/*.connect.go` and the web `*_pb.ts` files |
| A Go generator in `mise.toml` (`protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-connect-go`), or its runtime in `go.mod` (`google.golang.org/protobuf`, `connectrpc.com/connect`) | `mise run proto` | `pkg/proto/**/*.pb.go`, `pkg/proto/**/*.connect.go` and `internal/eventbus/cursor/cursorv1/*.pb.go` |
| `@bufbuild/protoc-gen-es` in `web/package.json` | `mise run web:generate` | `web/src/lib/connect/**/*_pb.ts` |

The generators run on this machine. No plugin runs on the buf registry. The Go generators are `go:` tools of `mise.toml`, like every other command-line tool of this repository, and `buf.gen.yaml` runs them by name. The web generator is a devDependency of `web/package.json`. So `mise.toml` and `web/package.json` hold the only generator pins, and `mise.lock` records the `mise.toml` versions. After a change to a version in `mise.toml`, run `mise install`, which updates `mise.lock`, and commit both files. Renovate bumps `protoc-gen-go` and `protoc-gen-connect-go` together with their runtime modules in `go.mod`, and a person merges that pull request. A test in `test/meta/` fails when a generator and its runtime have different versions. The module dependencies of `buf.yaml` still come from the buf registry when the local buf cache does not have them.

The header of each `*.pb.go` and `*_pb.ts` stub carries the generator version. The header of a `*.connect.go` stub does not. A Renovate bump that changes the output therefore fails that gate until the regenerated output is pushed to the bump pull request.

`mise run lint:proto` MUST pass after any proto change. Never edit a generated file by hand.

Each proto element needs a leading comment that is grounded in the Go code. The guide is `.claude/rules/proto-doc-comments.md`.
