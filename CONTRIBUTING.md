# Contributing

Contributions are welcome. See [AGENTS.md](AGENTS.md) for setup, commands, conventions and the
quality gate.

1. Create a branch (fork first if you lack write access).
2. Make your changes and pass the quality gate.
3. Open a pull request explaining what changed and why.

Report bugs through [Issues](https://github.com/ernilambar/chatmio/issues).

## Project layout

```
main.go                          Wails entrypoint and window options
app.go                           IPC bridge exposed to the frontend
menu.go                          application menu and Help links
pkg/ai                           OpenAI-compatible SSE chat client
pkg/config                       config.json load/save
pkg/db                           SQLite store and schema
pkg/state                        volatile runtime state file
pkg/webtools                     web_search / web_fetch tools
frontend/src/App.svelte          shell layout
frontend/src/lib/components      UI components
frontend/src/lib/stores          runes-based state
frontend/bindings                generated Go bindings
build/config.yml                 app identity and dev mode configuration
Taskfile.yml                     build, package and dev tasks
scripts/bundle.sh                quality gate, arm64 .app, zip and SHA256SUMS
scripts/dev.sh                   build and install the bundle to /Applications
.github/workflows/ci.yml         quality gate
.github/workflows/release.yml    build and publish the GitHub release
```

App identity (display name, version, and copyright) lives in `build/config.yml` under `info`; the
bundle identifier and version also live in `build/darwin/Info.plist` and `build/darwin/Info.dev.plist`.
`TestAppDetailsMatchBundleMetadata` keeps those files in sync.

## Web tools

`pkg/webtools` exposes `web_search` / `web_fetch` backed by Parallel's hosted MCP server, the Brave
Search API, or the Ollama web API. `searchProvider` in config selects the backend (default
`parallel`) and `parallelApiKey` / `braveApiKey` / `ollamaApiKey` hold its key. `webToolsEnabled`
is the global consent switch (off by default): turning it on starts new chats with web tools
enabled, and each chat keeps its own toggle to turn them off. Nothing is sent to a search provider
until it is on, and existing chats keep the value they were created with.

Parallel works without a key on its free anonymous tier and its search takes `objective` +
`search_queries`, so `Client.Definitions` returns provider-specific schemas; Brave and Ollama need a
key before the tools are enabled. Parallel and Ollama fetch pages through their own APIs; Brave
fetches locally and rejects loopback/private addresses. `streamReply` in `app.go` runs the OpenAI
tool-call loop (max 3 rounds, 3 calls each); tool steps are stored on the assistant message for
display only and are not replayed to the model.

## Building a bundle

`./scripts/bundle.sh` runs the quality gate, regenerates and checks the Wails bindings, builds the
arm64 bundle, and produces:

- `dist/Chatmio.app`
- `dist/Chatmio-macos-arm64.zip`
- `dist/SHA256SUMS`

## Release

Maintainers only. Users install through the Homebrew cask in
[ernilambar/homebrew-tap](https://github.com/ernilambar/homebrew-tap), so a release is not done until
the cask points at it.

1. Promote the changelog block with `npx --yes @nilambar/flatlog@3.4.0 release <version>`, bump
   `info.version` in `build/config.yml` and the matching `CFBundleShortVersionString` in
   `build/darwin/Info.plist` and `build/darwin/Info.dev.plist`, then commit them.
2. Tag and push:

   ```sh
   git tag -a v0.2.0 -m v0.2.0
   git push origin v0.2.0
   ```

   The tag must match `build/config.yml`, the plists and the changelog; GitHub Actions fails the
   workflow before publishing on a mismatch. Otherwise it builds on an arm64 runner, publishes
   `Chatmio-macos-arm64.zip` and `SHA256SUMS` with the version's flatlog notes plus the
   `**Full Changelog**` compare link, and dispatches `bump.yml` in the tap to update the cask. Do not
   use auto-generated notes or edit release bodies on GitHub.

3. Wait for the release workflow to finish:

   ```sh
   gh run watch "$(gh run list --workflow release.yml -L 1 --json databaseId -q '.[0].databaseId')"
   ```

4. Verify against the cask the workflow bumped:

   ```sh
   brew update
   brew audit --cask --online ernilambar/tap/chatmio
   brew upgrade --cask chatmio
   ```
