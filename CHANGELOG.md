# Changelog

## Edition 12 — Universal Memory Edition 12 (2026-12-24)

### Added

- **More → Open Browser Companion…**: a local browser page at `127.0.0.1` for vault search
  and context sharing inside any AI website. No extension, browser account, or AI API key
  is needed.
  - Search the open vault from the browser and review ranked excerpts (up to 12).
  - Select results, edit the context box, and copy reviewed context.
  - Paste useful AI answers and save them as new Markdown notes in `00 - Inbox`.
  - More → Stop Browser Companion ends the session; switching vaults or exiting also
    stops the listener.
- **Ask AI → Share with AI → Search vault files (up to 5 excerpts)**: whole-vault keyword
  search for supported notes and attachments before review and send.
- Whole-vault search engine (`source/memory_search.go`): UTF-8 Markdown, text, CSV/TSV,
  common text config and source files, DOCX body/header/footer text, PPTX slide text, and
  XLSX stored cell values and shared strings. Hidden folders, history, nested vaults,
  symlinks, and likely credential files are excluded. Matching uses weighted keywords,
  not semantic embeddings. Bounded limits apply per file and per search.
- `BROWSER_AND_MEMORY_GUIDE.md`: steps, coverage, limits, privacy, and local browser
  security notes.
- New tests for the browser session and whole-vault search (`memory_browser_test.go`,
  `memory_search_test.go`).
- Repository `README.md` and `CHANGELOG.md`.

### Security

- Local browser listener binds to `127.0.0.1` only, uses an OS-selected port and a random
  session token, checks exact host and origin on API requests, grants no CORS, loads no
  third-party scripts, sets a restrictive content security policy, and sends no-store
  headers. No AI credentials are exposed to the page.
- Nothing is selected for sharing by default. Ask AI still shares only the question unless
  you select a sharing option and approve the review.

### Changed

- Updated `SecondMemory.exe`, `source/` (including `ai_windows.go`, `main_windows.go`,
  `simple_windows.go`), and `SHA256SUMS.txt` for Edition 12.
- Updated `AI_SETUP.md` to point to the Browser Companion and whole-vault search.
- Updated `verification/` logs: `test-results.txt`, `build-results.txt`,
  `vet-results.txt`, and new `browser-results.txt`. Removed obsolete
  `icon-results.txt` and `race-results.txt`.
- Retained all Edition 11 features: supplied purple brain icon at seven resolutions,
  violet light/dark accents, Home dashboard, quick capture and quick task, capture review
  flow, unlinked notes review, and late-passage retrieval for Ask AI.

### Verified

- 80 portable automated tests pass on Linux with Go 1.23.2.
- Portable `go vet` passes. Windows amd64 GUI executable cross-compiles. JavaScript syntax
  check passes.
- Not verified: end-to-end browser UI and clipboard behavior (localhost navigation was
  blocked by administrator policy in the build environment), native Windows GUI, DPAPI
  credential storage, live AI provider calls, and Windows file replacement behavior. The
  executable is unsigned.

## Edition 11 — Second Brain Edition 11

- Supplied purple digital brain icon embedded at seven resolutions; header icon and violet
  light/dark accent colors.
- Home dashboard with Quick capture, Quick task, Inbox, Unlinked notes, Today, Graph,
  recently edited notes, and task overview.
- Ctrl+Q quick capture without saving the current draft; Ctrl+Shift+Q quick tasks;
  Ctrl+Enter to save.
- Capture review flow in `00 - Inbox` with Note → Mark capture reviewed and Return capture
  to inbox.
- Unlinked notes review queue.
- Ask AI late-passage retrieval for long notes, with review before send.

## Edition 10 — Canvas & Database Edition 10

- Interactive Canvas workspace (`.canvas` files in `Views/`).
- Native notes database table over saved Markdown notes.
- Retained Edition 9 and earlier features: Notes, Graph, Ask AI, calendar, tasks,
  attachments, vault switching, backups, and revision history.

## Earlier editions

- Edition 8 design notes are in `EDITION_8_DESIGN_NOTES.md`.
- Edition 9 added Canvas export and related graph and vault features.
