# AGENTS.md

## Overview

Chatmio is a macOS desktop client for OpenAI-compatible chat APIs. The backend is Go (Wails v3)
and the frontend is Svelte 5 + TypeScript + Vite + Tailwind CSS 4.

## Setup

Requires macOS 15 on Apple silicon (arm64 only), Go (version from `go.mod`), Node.js 24, Xcode
command line tools, and the Wails v3 CLI (`wails3`) pinned to the `github.com/wailsapp/wails/v3`
version in `go.mod`. Do not add Intel, universal, or non-macOS build paths.

```sh
export CGO_ENABLED=1
go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
export PATH="$(go env GOPATH)/bin:$PATH"
npm --prefix frontend ci
```

No `.env` file is required. The app reads and writes `config.json` and `chats.db` in the OS app
data directory; base URL, API key, and models are configured in the in-app settings panel.

## Commands

```sh
wails3 dev                               # run the app in development
./scripts/dev.sh                         # debug build, install to /Applications, relaunch
npm --prefix frontend run build          # build frontend assets (embeds into the Go binary)
go build -o /dev/null .                  # build the Go app
./scripts/bundle.sh                      # full quality gate + release bundle in dist/
go test ./...                            # test
go vet ./...                             # lint
gofmt -w .                               # format Go
npx prettier@3 --write "**/*.md"         # format Markdown after edits
npm --prefix frontend run check          # typecheck Svelte/TypeScript
npx --yes @nilambar/flatlog@3.4.0 validate   # validate CHANGELOG.md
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
```

## Conventions

- `main.go` embeds `frontend/dist`, so build the frontend before any Go compile or `go vet` on a
  fresh checkout. `frontend/bindings` is generated: never edit it by hand; regenerate with
  `wails3 generate bindings -clean=true -ts`, normalize file modes with
  `find frontend/bindings -type f -exec chmod 644 {} +`, and commit the result. Exported methods on
  `App` in `app.go` are the frontend/backend IPC contract.
- Use Svelte 5 runes (`$state`, `$derived`, `$props`) and Tailwind utility classes. Shared UI state
  belongs in the runes-based stores under `frontend/src/lib/stores`; do not introduce legacy Svelte
  stores or a second styling system.
- Persistence is backend-only: config through `pkg/config`, chats and messages through `pkg/db`. The
  frontend calls Wails bindings instead of touching files or SQLite. Temporary chats use a separate
  in-memory store (`db.OpenMemory`) so their threads, messages, and attachments never reach disk;
  do not persist them or include them in thread listings.
- Pre-release: no config or database migrations. Change the schema in place; developers delete
  `chats.db` / `config.json` after a breaking change. Do not add backward-compatibility code.
- Keep commits focused with a concise subject line.

## Gotchas

- Bundle-only behaviour (Dock icon, app menu, LaunchServices registration) comes from the
  installed app bundle, not a bare binary; `./scripts/dev.sh` installs it to `/Applications`.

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
