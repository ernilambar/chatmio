# Changelog

## 0.1.3 - 2026-12-06
- Added: full-page settings view in place of the settings modal
- Fixed: harden Markdown rendering and temporary chat storage
- Fixed: block private addresses and unsafe redirects in web tools
- Fixed: guard chat switching and sending against races

## 0.1.2 - 2026-11-23
- Added: Parallel as the default keyless web search provider
- Changed: make web search opt-in and inherit it in new chats
- Changed: refine the settings panel
- Changed: move chat rename and delete into the sidebar context menu
- Fixed: duplicate blank chats
- Fixed: model list status in settings
- Fixed: unreachable provider message

## 0.1.1 - 2026-11-11
- Added: Brave Search support
- Added: Homebrew tap release
- Added: connection test, stream timeout, and dialog accessibility
- Added: non-streaming fallback and chat suggestions
- Changed: app window opens maximized on launch

## 0.1.0 - 2026-11-10
- Added: OpenAI-compatible chat UI with streaming replies and Markdown
- Added: per-chat models, attachments, chat search, and message actions
- Added: temporary chat mode, sidebar toggle, About dialog, and read aloud
- Added: web search and page fetch tools via Ollama
- Added: per-model generation settings and appearance themes
- Fixed: show provider error messages instead of raw JSON
- Fixed: save settings without a chat model
