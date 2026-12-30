# Chatmio

Fast macOS desktop client for any OpenAI-compatible API.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/chatmio?style=flat&logo=github&label=release&color=007ec6)](https://github.com/ernilambar/chatmio/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/ernilambar/chatmio/ci.yml?branch=main&style=flat&logo=github&label=CI)](https://github.com/ernilambar/chatmio/actions/workflows/ci.yml)
[![macOS 15 or later, Apple Silicon](https://img.shields.io/badge/macOS%2015%2B-Apple%20Silicon-007ec6?style=flat&logo=apple)](#requirements)
[![License](https://img.shields.io/github/license/ernilambar/chatmio?style=flat&label=License&color=007ec6)](LICENSE)

## Features

- Streaming replies with GitHub-flavored Markdown, syntax highlighting, and copy buttons.
- Searchable model picker with per-chat model selection and generation overrides.
- Image and text-file attachments.
- Searchable chat history (⌘K) with rename, delete, retry, regenerate, and edit.
- Temporary chats (⌘⇧N) kept in memory only.
- Keyboard shortcuts for chats, search, composer, and settings.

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
