# Changelog

## X.X.X - YYYY-MM-DD

- Added: Restore window size, position, and maximised status across restarts
- Changed: Upgrade to Wails v3

## 0.1.4 - 2026-12-17

- Fixed: Raw tool-call markup in replies after the web tool limit

## 0.1.3 - 2026-12-06

- Added: Full-page settings view in place of the settings modal
- Fixed: Harden Markdown rendering and temporary chat storage
- Fixed: Block private addresses and unsafe redirects in web tools
- Fixed: Guard chat switching and sending against races

## 0.1.2 - 2026-11-23

- Added: Parallel as the default keyless web search provider
- Changed: Make web search opt-in and inherit it in new chats
- Changed: Refine the settings panel
- Changed: Move chat rename and delete into the sidebar context menu
- Fixed: Duplicate blank chats
- Fixed: Model list status in settings
- Fixed: Unreachable provider message

## 0.1.1 - 2026-11-11

- Added: Brave Search support
- Added: Homebrew tap release
- Added: Connection test, stream timeout, and dialog accessibility
- Added: Non-streaming fallback and chat suggestions
- Changed: App window opens maximized on launch

## 0.1.0 - 2026-11-10

- Added: OpenAI-compatible chat UI with streaming replies and Markdown
- Added: Per-chat models, attachments, chat search, and message actions
- Added: Temporary chat mode, sidebar toggle, About dialog, and read aloud
- Added: Web search and page fetch tools via Ollama
- Added: Per-model generation settings and appearance themes
- Fixed: Show provider error messages instead of raw JSON
- Fixed: Save settings without a chat model
