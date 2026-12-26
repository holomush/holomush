<!--
  ~ SPDX-License-Identifier: Apache-2.0
  ~ Copyright 2026 HoloMUSH Contributors
-->

# HoloMUSH

<p align="center"><img src="assets/brand/readme-banner.png" alt="HoloMUSH" width="640"></p>

A modern MUSH platform combining classic text-based multiplayer gameplay with contemporary technology.

[![CI](https://github.com/holomush/holomush/actions/workflows/ci.yaml/badge.svg)](https://github.com/holomush/holomush/actions/workflows/ci.yaml)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/holomush/holomush)](https://goreportcard.com/report/github.com/holomush/holomush)

## Status

**Core systems implemented** — Telnet server, event-driven architecture with an append-only audit log, Lua plugin system, world model, and ABAC access control.

### What Works Now

- Telnet server with session persistence and event replay
- Lua plugin system (gopher-lua) with manifest-defined ABAC policies
- World model: locations, exits, objects, scenes, characters
- ABAC (Attribute-Based Access Control) with Cedar-inspired policy DSL
- Seed policies for player, builder, and admin roles
- Plugin policy lifecycle: install on load, remove on unload, atomic replace
- `say`, `pose`, `look`, `go`, building commands (`dig`, `link`)

### Planned Features

- Web client (SvelteKit PWA)
- Character creation and player accounts
- Go binary plugins (go-plugin) for complex extensions
- Operator admin tools and control plane

## Quick Start

### Prerequisites

Install [mise](https://mise.jdx.dev/) and Docker with Compose. The dev stack runs PostgreSQL in a container. The project scripts need bash 4.1 or later as the first `bash` on `PATH`. The system bash of macOS is 3.2, so install a current one there, for example with Homebrew. `mise run setup` checks this. Review the project tool definitions before you trust the checkout.

### Build and Run

```bash
mise trust
mise install --locked
mise run setup

# Start full stack (Postgres + core + gateway in Docker)
mise run dev

# Connect via telnet
telnet localhost 4201

# Or visit the web client at http://localhost:8080/terminal
```

### Test Credentials

- Username: `testuser`
- Password: `password`

### Available Commands

| Command                 | Description                          |
| ----------------------- | ------------------------------------ |
| `connect <user> <pass>` | Authenticate and enter the game      |
| `look`                  | Describe current location            |
| `say <message>`         | Speak to others in the room          |
| `pose <action>`         | Emote an action (e.g., `pose waves`) |
| `go <exit>`             | Move through an exit                 |
| `dig <exit> to "<loc>"` | Create a new location with exit      |
| `link <exit> to <target>`| Link current location to another     |
| `help`                  | List available commands               |
| `quit`                  | Disconnect (session persists)        |

## Architecture

- **Go core** with event-oriented architecture
- **Dual protocol**: telnet + web (planned)
- **Lua plugins** (gopher-lua) with go-plugin for complex extensions (planned)
- **NATS JetStream** (embedded) for real-time event delivery; **PostgreSQL** for identity, ABAC, and audit projection
- **ABAC engine** with Cedar-inspired DSL, in-memory policy cache with push-based invalidation
- **SvelteKit web client** with terminal UI, ANSI rendering, and session persistence

See [Architecture](https://holomush.dev/contributing/explanation/architecture/) for details.

## Development

This project tracks work in [GitHub Issues](https://github.com/holomush/holomush/issues) and follows TDD principles.

```bash
# Run tests
mise run test

# Run tests with coverage
mise run test:cover

# Lint code
mise run lint

# Format code
mise run fmt

# Generate EBNF grammar + railroad diagram
mise run generate:ebnf

# Generate plugin JSON schema
mise run generate:schema
```

See [CLAUDE.md](CLAUDE.md) for AI assistant guidelines.

## Release Verification

Run `mise run release:verify -- vX.Y.Z` with the published tag. See [Verifying Releases](https://holomush.dev/operating/how-to/deploy/verifying-releases/) for the required tools and the limits of historical evidence.

## Documentation

- [Architecture](https://holomush.dev/contributing/explanation/architecture/) - System design overview
- [Plugin Guide](https://holomush.dev/extending/tutorials/plugin-guide/) - Writing plugins with ABAC policies
- [Contributing](CONTRIBUTING.md) - Contribution guidelines

## License

Apache 2.0 - See [LICENSE](LICENSE) for details.
