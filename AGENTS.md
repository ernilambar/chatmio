# AGENTS.md

## Overview

Chatmio is a macOS desktop client for OpenAI-compatible chat APIs. The backend is Go
(Wails v3) and the frontend is Svelte 5 + TypeScript + Vite + Tailwind CSS 4.

Optional web tools: `pkg/webtools` exposes `web_search` / `web_fetch` backed by Parallel's
hosted MCP server, the Brave Search API, or the Ollama web API. `searchProvider` in config selects
the backend (default `parallel`) and `parallelApiKey` / `braveApiKey` / `ollamaApiKey` hold its key;
`webToolsEnabled` is the global consent switch (off by default): turning it on starts new chats
with web tools enabled, and each chat keeps its own toggle to turn them off. Nothing is sent to a
search provider until it is on. Existing chats keep the value they were created with. Parallel
works without a key on
its free anonymous tier and its search takes `objective` + `search_queries`, so
`Client.Definitions` returns provider-specific schemas; Brave and Ollama need a key before the tools
are enabled. Parallel and
Ollama fetch pages through their own APIs; Brave fetches locally and rejects loopback/private
addresses. `streamReply` in `app.go` runs the OpenAI tool-call loop (max 3 rounds, 3 calls each); tool steps are
stored on the assistant message for display only and are not replayed to the model.

## Setup

Supported platform: macOS on Apple silicon (arm64 only).

Prerequisites: Go (version from `go.mod`), Node.js 24, Xcode command line tools, and the Wails v3 CLI
(`wails3`) pinned to the `github.com/wailsapp/wails/v3` version in `go.mod`.

```sh
export CGO_ENABLED=1
go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
export PATH="$(go env GOPATH)/bin:$PATH"
npm --prefix frontend ci
```

No `.env` file is required. The app reads and writes `config.json` and `chats.db` in the OS app data
directory; base URL, API key, and models are configured in the in-app settings panel.

## Commands

```sh
npm --prefix frontend ci                 # install frontend dependencies
export CGO_ENABLED=1                     # required for the Go/Wails build
wails3 dev                               # run the app in development
npm --prefix frontend run build          # build frontend assets (embeds into the Go binary)
go build -o /dev/null .                  # build the Go app
./scripts/bundle.sh                      # full quality gate + release bundle in dist/
go test ./...                            # test
go vet ./...                             # lint
gofmt -w .                               # format Go
npm --prefix frontend run check          # typecheck Svelte/TypeScript
npx --yes @nilambar/flatlog@3.4.0 validate   # validate CHANGELOG.md
npx prettier@3 --write "**/*.md"              # format Markdown after edits
```

## Changelog

`CHANGELOG.md` is managed with [flatlog](https://github.com/ernilambar/flatlog) and is the only
source of GitHub release bodies. Entries are flat bullets prefixed `Added:`, `Changed:`, or
`Fixed:`, grouped in that order under each version header; the text after the prefix starts with a
capital letter. Use the pinned CLI:

```sh
npx --yes @nilambar/flatlog@3.4.0 next                  # start an unreleased block
npx --yes @nilambar/flatlog@3.4.0 bullet "Added: ..."   # add an entry
npx --yes @nilambar/flatlog@3.4.0 release 1.2.3         # promote the block when releasing
npx --yes @nilambar/flatlog@3.4.0 validate              # check structure
```

Before tagging, promote the unreleased block with `release <version>` and confirm `validate
<version>` passes; the version must match `info.version` in `build/config.yml` (and the matching
`CFBundleShortVersionString` in `build/darwin/Info.plist` and `Info.dev.plist`). The release
workflow derives the version from the tag and runs `get-release-notes <version>`, appending the
`**Full Changelog**` compare link. Do not use auto-generated notes or edit release bodies on
GitHub. `ci.yml` validates `CHANGELOG.md`, and `release.yml` validates it against the tag before
building.

## Conventions

- `main.go` embeds `frontend/dist`, so build the frontend before any Go compile or `go vet` on a
  fresh checkout.
- Treat `frontend/bindings` as generated code: never edit it by hand. Regenerate with
  `wails3 generate bindings -clean=true -ts`, normalize file modes with
  `find frontend/bindings -type f -exec chmod 644 {} +`, and commit the result. The exported
  methods on `App` in `app.go` are the frontend/backend IPC contract.
- Use Svelte 5 runes (`$state`, `$derived`, `$props`) and Tailwind utility classes. Shared UI state
  belongs in the runes-based stores under `frontend/src/lib/stores`; do not introduce legacy Svelte
  stores or a second styling system.
- Persistence is backend-only: config through `pkg/config`, chats and messages through `pkg/db`.
  The frontend must call Wails bindings instead of touching files or SQLite. Temporary chats use a
  separate in-memory store (`db.OpenMemory`) so their threads, messages, and attachments never reach
  disk; do not persist them or include them in thread listings.
- Pre-release: no config or database migrations. Change the schema in place; developers delete
  `chats.db` / `config.json` after a breaking change. Do not add backward-compatibility code.
- Keep the app macOS arm64 only. Do not add Intel, universal, or non-macOS build paths.

## Quality gate

Run from the repository root and confirm every command exits 0 before declaring a task complete:

```sh
export CGO_ENABLED=1
npm --prefix frontend ci
npm --prefix frontend run build
npm --prefix frontend run check
"$(go env GOPATH)/bin/wails3" generate bindings -clean=true -ts
find frontend/bindings -type f -exec chmod 644 {} +
test -z "$(git status --porcelain -- frontend/bindings)"
test -z "$(gofmt -l .)"
npx --yes @nilambar/flatlog@3.4.0 validate
go vet ./...
go test ./...
go build -o /dev/null .
npx prettier@3 --check "**/*.md"
```

The two `test -z` checks require generated bindings to be committed and all Go files formatted; fix
and re-run rather than skipping them. `./scripts/bundle.sh` runs the equivalent checks plus the
arm64 app bundle build when a full release artifact is needed.
