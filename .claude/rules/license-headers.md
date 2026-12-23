---
paths:
  - "**/*.go"
  - "**/*.sh"
  - "**/*.proto"
  - "**/*.yaml"
  - "**/*.yml"
---

# License Headers

| Requirement | Description |
| --- | --- |
| **MUST** include an SPDX header | `.go`, `.sh` and `.proto` files (Apache-2.0) |
| **SHOULD** include an SPDX header | YAML configs where appropriate |
| **MUST NOT** add one to generated files | Skip `*.pb.go` |

`mise run fmt` applies the headers through `license-eye`, and `mise run license:check` and CI verify them. The checked directories are `api/`, `cmd/`, `internal/`, `pkg/`, `plugins/` and `scripts/`.
