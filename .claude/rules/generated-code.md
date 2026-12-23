---
paths:
  - "api/proto/**"
  - "pkg/proto/**"
  - "buf.gen*.yaml"
  - "web/buf.gen.yaml"
  - "web/src/lib/connect/**"
---

# Generated Code

Some generated output is committed. Regenerate it and commit it in the **same change**, or CI fails a stale-diff check. The `Lint` job and the `pr-prep` fast lane run `mise run proto:check` and `mise run web:generate:check`, which regenerate and fail on any modified or untracked stub.

| After a change to | Run | Commit |
| --- | --- | --- |
| `api/proto/**` schemas | `mise run proto && mise run web:generate` | `pkg/proto/**/*.pb.go` and the web `*_pb.ts` files |
| `buf.gen.yaml` or `buf.gen.internal.yaml` plugin pins | `mise run proto` | `pkg/proto/**/*.pb.go` and `internal/eventbus/cursor/cursorv1/*.pb.go` |
| `web/buf.gen.yaml` es pin (and `@bufbuild/protoc-gen-es`) | `mise run web:generate` | `web/src/lib/connect/**/*_pb.ts` |

Each stub header carries the generator version. A Renovate bump of a codegen pin therefore fails that gate until the regenerated output is pushed to the bump pull request.

`mise run lint:proto` MUST pass after any proto change. Never edit a generated file by hand.

Each proto element needs a leading comment that is grounded in the Go code. The guide is `.claude/rules/proto-doc-comments.md`.
