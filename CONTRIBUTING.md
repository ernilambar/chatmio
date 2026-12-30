# Contributing

Contributions are welcome. This project targets macOS 15 on Apple silicon only; keep changes working
on arm64 and do not add Intel, universal, or non-macOS build paths.

## Prerequisites

- macOS on Apple silicon
- macOS 15 (Sequoia) or later
- Go (version from `go.mod`)
- Node.js 24
- Xcode command line tools
- Wails v3 CLI (`wails3`) pinned to the `github.com/wailsapp/wails/v3` version in `go.mod`

## Setup

```sh
export CGO_ENABLED=1
go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
export PATH="$(go env GOPATH)/bin:$PATH"
npm --prefix frontend ci
```

No `.env` file is required. At runtime the app reads and writes `config.json` and `chats.db` in the
OS app data directory; configure the base URL, API key, and models in the in-app settings panel.

## Running

```sh
wails3 dev
```

To test the installed bundle (Dock icon, app menu, LaunchServices registration):

```sh
scripts/dev.sh             # debug build
scripts/dev.sh --release   # publishable build, same as scripts/bundle.sh
```

## Project layout

```
main.go                          Wails entrypoint and window options
app.go                           IPC bridge exposed to the frontend
menu.go                          application menu and Help links
pkg/ai                           OpenAI-compatible SSE chat client
pkg/config                       config.json load/save
pkg/db                           SQLite store and schema
frontend/src/App.svelte          shell layout
frontend/src/lib/components      UI components
frontend/src/lib/stores          runes-based state
frontend/bindings                generated Go bindings
build/config.yml                 app identity and dev mode configuration
Taskfile.yml                     build, package and dev tasks
scripts/bundle.sh                quality gate, arm64 .app, zip and SHA256SUMS
scripts/dev.sh                   build and install the bundle to /Applications
scripts/release.sh               tag and push a release
.github/workflows/ci.yml         quality gate
.github/workflows/release.yml    build and publish the GitHub release
```

App identity (display name, version, and copyright) lives in `build/config.yml` under `info`; the
bundle identifier and version also live in `build/darwin/Info.plist` and `build/darwin/Info.dev.plist`.
`TestAppDetailsMatchBundleMetadata` keeps those files in sync.

## Quality gate

Run from the repository root and confirm every command exits 0 before opening a pull request:

```sh
export CGO_ENABLED=1
npm --prefix frontend ci
npm --prefix frontend run build
npm --prefix frontend run check
"$(go env GOPATH)/bin/wails3" generate bindings -clean=true -ts
find frontend/bindings -type f -exec chmod 644 {} +
test -z "$(git status --porcelain -- frontend/bindings)"
test -z "$(gofmt -l .)"
npx --yes @nilambar/flatlog@3.2.0 validate
go vet ./...
go test ./...
go build -o /dev/null .
```

The two `test -z` checks require generated bindings to be committed and all Go files formatted.

## Conventions

- `main.go` embeds `frontend/dist`, so build the frontend before any Go compile or `go vet` on a
  fresh checkout.
- `frontend/bindings` is generated. Never edit it by hand; regenerate with
  `wails3 generate bindings -clean=true -ts`, normalize file modes with
  `find frontend/bindings -type f -exec chmod 644 {} +`, and commit the result. Exported methods on
  `App` in `app.go` are the frontend/backend IPC contract.
- Use Svelte 5 runes (`$state`, `$derived`, `$props`) and Tailwind utility classes. Shared UI state
  belongs in the runes-based stores under `frontend/src/lib/stores`.
- Persistence is backend-only: config through `pkg/config`, chats and messages through `pkg/db`.
  The frontend calls Wails bindings instead of touching files or SQLite.
- Keep commits focused and use a concise subject line.

## Building a bundle

```sh
scripts/bundle.sh
```

This runs the quality gate, regenerates and checks the Wails bindings, builds the arm64 bundle, and
produces:

- `dist/Chatmio.app`
- `dist/Chatmio-macos-arm64.zip`
- `dist/SHA256SUMS`

## Release

Maintainers only. Users install through the Homebrew cask in
[ernilambar/homebrew-tap](https://github.com/ernilambar/homebrew-tap), so a release is not done until
the cask points at it.

1. Bump `info.version` in `build/config.yml` and the matching version in `build/darwin/Info.plist`
   and `build/darwin/Info.dev.plist`, then commit them.
2. Tag and push:

   ```sh
   scripts/release.sh v0.2.0
   ```

   The tag must match `build/config.yml`; the script builds locally, verifies the tree is still clean,
   creates the tag, and pushes it. GitHub Actions then builds on an arm64 runner and publishes
   `Chatmio-macos-arm64.zip` and `SHA256SUMS` as a GitHub release.
3. Wait for the release workflow to finish:

   ```sh
   gh run watch "$(gh run list --workflow release.yml -L 1 --json databaseId -q '.[0].databaseId')"
   ```

4. Bump the cask from the tap checkout (version without the `v`):

   ```sh
   cd ~/Code/personal/homebrew-tap
   git pull
   bin/release-cask chatmio 0.2.0
   ```

   The script downloads the published zip, hashes it, and rewrites `version` and `sha256` in
   `Casks/chatmio.rb`.
5. Commit and push the tap:

   ```sh
   git commit -am "chatmio 0.2.0"
   git push
   ```

6. Verify against the installed tap:

   ```sh
   brew update
   brew audit --cask --online ernilambar/tap/chatmio
   brew upgrade --cask chatmio
   ```
