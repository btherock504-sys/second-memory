# Edition 12 verification

- 80 portable top-level automated tests passed, including whole-vault search of Markdown, text and synthetic DOCX/XLSX/PPTX, exclusions, local HTTP API authorization (token/origin/host), search and new-note capture.
- Portable go vet passed. Windows amd64 GUI executable cross-compiled with Go 1.23.2. JavaScript syntax check passed.
- Original icon resource and artwork retained; source included. No user vault or credentials bundled.
- Headless Chromium navigation to localhost was blocked by administrator policy (ERR_BLOCKED_BY_ADMINISTRATOR), so end-to-end browser UI and clipboard behavior remain unverified. Native Windows GUI, DPAPI, live provider calls and Windows file replacement behavior remain untested. Executable is unsigned.
- Search uses bounded keyword retrieval, not semantic indexing; some formats are unsupported. See BROWSER_AND_MEMORY_GUIDE.md.
