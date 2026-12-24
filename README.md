# Second Memory — Universal Memory Edition 12

Second Memory is a local-first, portable Windows 64-bit desktop application for notes, a
knowledge graph, canvas boards, a notes database, tasks, calendar, attachments, vault
backups, and optional AI chat. Edition 12 adds **Browser Companion** and **whole-vault
search in Ask AI** so that your saved notes and attachments can be used inside any AI
website.

**Download:** [SecondMemory_Universal_Memory_Edition_12.zip](https://github.com/btherock504-sys/second-memory/releases/download/v12/SecondMemory_Universal_Memory_Edition_12.zip)

- SHA-256 of the ZIP: `53019ac2260dde9c190807ff6b8f1367a498de09fc4cc6c242d079811b192eb5`
- Size: 4,191,282 bytes
- Earlier release: [v11](https://github.com/btherock504-sys/second-memory/releases/tag/v11)

## New in Edition 12

### More → Open Browser Companion

Open a vault, then choose **More → Open Browser Companion…**. Your default browser opens a
local page at `127.0.0.1` with a temporary session URL. No browser extension, browser
account, or AI API key is needed.

- **Search your vault from the browser.** Enter a question or specific search words and
  click **Search vault**. The companion searches the currently opened vault folder
  recursively and shows up to 12 ranked excerpts from supported saved notes and
  attachments.
- **Review and copy context for any AI website.** Select the results you want. Nothing is
  selected at first. Edit the context box to remove sensitive information, then click
  **Copy reviewed context** and paste it into ChatGPT, Gemini, Claude, Copilot, or any
  other AI website. The companion does not inject into the AI page and does not monitor
  its chats.
- **Save AI answers into the Inbox.** Copy useful text from the AI website, paste it into
  **Save useful AI responses**, and select **Save to vault inbox**. The app creates a new
  Markdown note in `00 - Inbox`. Press F5 in the desktop app to reload saved notes.
- **Stop the session.** Choose **More → Stop Browser Companion**, switch vaults, or exit
  the app. Old session URLs then stop working. Do not share the session URL.

The local listener binds to `127.0.0.1` on an OS-selected port, uses a random session
token, checks host and origin on API requests, grants no CORS, loads no third-party
scripts, and sends no-store headers. No AI credentials are exposed to the page.

### Ask AI → Share with AI → Search vault files

In **Ask AI → Chat**, select **Search vault files (up to 5 excerpts)** under
**Share with AI**. Click **Review request** to inspect the exact text and destination
before you send it. The default remains sharing nothing but the question.

### Coverage and limits

- Search supports UTF-8 Markdown, text, CSV/TSV, common text config and source files,
  DOCX body/header/footer text, PPTX slide text, and XLSX stored cell values and shared
  strings. Office extraction is partial.
- PDF, images/OCR, legacy Office files, encrypted documents, executables, and ZIP archives
  are not read. Hidden folders, history, nested vaults, symlinks, and likely credential
  files are excluded. Filename filtering is heuristic and does not guarantee secret
  removal.
- Matching uses weighted keywords, not semantic embeddings or a vector index. Excerpts are
  bounded and are not complete documents.
- Limits: 8 MiB per supported file or Office XML expansion, 64 MiB aggregate extracted
  text, 256 MiB input files, 10,000 visited entries, up to 24 non-stopword query terms.
- Browser and organization policies can block localhost navigation or clipboard access.
  If blocked, use the desktop Ask AI and copy features.

See [BROWSER_AND_MEMORY_GUIDE.md](BROWSER_AND_MEMORY_GUIDE.md) for the full steps, privacy
notes, and limits.

### Retained from Edition 11

- Supplied purple digital brain icon, embedded in the Windows executable at seven
  resolutions, plus violet light/dark accent colors.
- Home: Quick capture, Quick task, Inbox, Unlinked notes, Today, Graph, recently edited
  notes, and task overview.
- Ctrl+Q captures a note without leaving or saving the current draft. Ctrl+Shift+Q creates
  Markdown tasks, one per line. Ctrl+Enter saves the capture.
- Captures create independent Markdown files in `00 - Inbox`. Note → Mark capture reviewed
  removes a capture from the pending queue without deleting it.
- Ask AI can use relevant excerpts from later passages in long notes. AI stays optional;
  review the exact text and destination before sending.

All Edition 10 features remain: Notes, Graph, Ask AI, Canvas, Database, calendar, tasks,
attachments, vault switching, backups, and revision history.

## Upgrade

1. Close Second Memory. Back up your vault and `SecondMemory.settings.json`.
2. Extract the release ZIP and copy **only `SecondMemory.exe`** into your existing app
   folder, replacing the old executable. Keep a backup of the old executable elsewhere.
3. Keep your vault files, attachments, settings, and saved views. The package contains no
   user notes or API credentials.

## Package contents

| File | Purpose |
| --- | --- |
| `SecondMemory.exe` | Windows 64-bit portable application (unsigned) |
| `SecondMemory.ico` | Application icon |
| `Logo.png` | Logo artwork |
| `README.txt` | Short package readme |
| `BROWSER_AND_MEMORY_GUIDE.md` | Browser Companion and whole-vault search guide |
| `SECOND_BRAIN_GUIDE.md` | Capture, review, connect, retrieve, and graph guide |
| `CANVAS_DATABASE_GUIDE.md` | Canvas and notes database guide |
| `VAULT_GUIDE.md` | Vault, backup, and revision history guide |
| `USER_GUIDE.md` | Notes, editor, tasks, calendar, and shortcuts |
| `AI_SETUP.md` | Optional AI provider setup and sharing choices |
| `EDITION_8_DESIGN_NOTES.md` | Design notes from Edition 8 |
| `VERIFICATION.md` | Automated test summary and untested Windows runtime areas |
| `SHA256SUMS.txt` | SHA-256 sums for every shipped file |
| `source/` | Go source, `go.mod`, `BUILD.txt`, tests, and supplied artwork assets |
| `verification/` | Test, vet, build, and browser verification logs |

## Repository layout

- `AUTHORS.md`, `LINKS.md` — project credits and links (repository only).
- `README.md`, `CHANGELOG.md` — this page and the release history (repository only).
- App files, guides, `source/`, and `verification/` are the Edition 12 package contents.

## Build and test

Go 1.23 or newer is needed. The app uses only the Go standard library on Windows.

```sh
cd source
go test ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o ../SecondMemory.exe .
```

Cross-build from Linux or macOS:

```sh
cd source
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o ../SecondMemory.exe .
```

The Windows DPAPI credential test runs only on Windows. A Linux test run does not validate
Windows credential encryption or native window rendering.

## Verification and limits

- 80 portable automated tests pass, including whole-vault search of Markdown, text, and
  synthetic DOCX/XLSX/PPTX files, exclusions, local HTTP API authorization, search, and
  new-note capture.
- Portable `go vet` passes. The Windows amd64 GUI executable cross-compiles with Go
  1.23.2. The JavaScript syntax check passes.
- End-to-end browser UI and clipboard behavior were not verified in the build
  environment because localhost navigation was blocked by administrator policy. Native
  Windows GUI, DPAPI storage, live provider calls, and Windows file replacement behavior
  remain untested. The executable is unsigned.

See [VERIFICATION.md](VERIFICATION.md) for details.

## Credits

- Author: HUMANArsonist (`btherock504-sys`)
- Co-author: Gintoki504

See [AUTHORS.md](AUTHORS.md).
