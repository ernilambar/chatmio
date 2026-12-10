# Chatmio

Fast macOS desktop client for any OpenAI-compatible API.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/chatmio?style=flat&logo=github&label=release&color=007ec6)](https://github.com/ernilambar/chatmio/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/ernilambar/chatmio/ci.yml?branch=main&style=flat&logo=github&label=CI)](https://github.com/ernilambar/chatmio/actions/workflows/ci.yml)
[![macOS 15 or later, Apple Silicon](https://img.shields.io/badge/macOS%2015%2B-Apple%20Silicon-007ec6?style=flat&logo=apple)](#requirements)
[![License](https://img.shields.io/github/license/ernilambar/chatmio?style=flat&label=License&color=007ec6)](LICENSE)

## Features

- Searchable model picker with per-chat model selection.
- Streaming replies with GitHub-flavored Markdown, syntax highlighting, and copy buttons.
- Falls back to a plain JSON response when a provider ignores streaming.
- Image and text-file attachments; unsupported binary files are rejected before sending.
- Search chats and messages (⌘K); rename, delete, retry, regenerate, or edit messages.
- Empty chats show a time-of-day greeting and a few suggested prompts.
- Temporary chats (⌘⇧N) stay in memory only and are discarded when you leave the chat or quit the
  app.
- Stop a streaming reply with the stop button or Esc; received text is kept.
- Test the provider connection from Settings before saving; a reply that receives no data for two
  minutes stops with an error instead of hanging.
- The Help menu opens the documentation and the issue tracker.
- Shortcuts: ⌘N new chat, ⌘⇧N temporary chat, ⌘K search, ⌘L focus composer, ⌘, settings, Esc stop.

## Requirements

- macOS 15 (Sequoia) or later on Apple silicon (arm64 only)
- An OpenAI-compatible API endpoint and key

## Install

Install with [Homebrew](https://brew.sh):

```sh
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install --cask ernilambar/tap/chatmio
```

The app is ad-hoc signed, not notarized; the cask clears the quarantine flag. Upgrade with
`brew upgrade --cask chatmio`; remove settings and chat history too with
`brew uninstall --zap --cask chatmio`.

## Configuration

Open Settings (⌘,) and set the base URL, API key, chat model, and optional title model, system
prompt, context window, and generation defaults. New chats start from these defaults and can
override or clear them per chat. Thread titles use the title model, falling back to the chat model
when it is unset.

Settings and chat history are stored in the OS app data directory (`config.json` and `chats.db`).
API keys are stored in plain text in `config.json` for now; OS keychain support is planned.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, commands, project layout, the quality gate, and
release steps.

## License

[MIT](LICENSE) © Nilambar Sharma ([nilambar.net](https://nilambar.net/))
