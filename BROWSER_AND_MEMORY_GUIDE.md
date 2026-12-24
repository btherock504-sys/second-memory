# Second Memory — Universal Memory Edition 12

## Upgrade without moving your memory
1. Close Edition 11. Back up your application folder, `SecondMemory.settings.json`, and your actual vault separately.
2. Extract this release into a temporary folder. Copy **only SecondMemory.exe** to your existing application folder, replacing the old executable. Keep the old EXE backup outside the active folder. Existing saved settings, vault paths, notes, attachments, graph, and Windows-encrypted AI profiles use the same locations and formats.
3. Open Second Memory. If necessary, choose More → Vault and backups → Open existing vault and choose the extracted work vault's parent folder (the one containing notes, attachments and history). For an ordinary Markdown folder use Open Markdown / Obsidian folder instead.

## Use memory inside any browser-based AI
1. Open the desired vault in Second Memory. Click **More → Open Browser Companion…**. Your default browser opens a local page at 127.0.0.1 with a temporary session URL. Keep the desktop application running. No extension, browser account or AI API key is needed for this workflow.
2. Open ChatGPT, Gemini, Claude, Copilot or your preferred AI website in another tab/window. In Browser Companion, enter a question or specific search words, and click **Search vault**.
3. Select relevant results. Nothing is selected initially. Read each excerpt, edit the context box to remove sensitive information, then click **Copy reviewed context**. If the clipboard is unavailable, use Ctrl+C on the selected text.
4. Paste into your AI site's prompt with your question. Submit only if authorized to share the information. The AI website receives only what you submit; it does not have direct access to the vault. The companion does not inject into the AI page or monitor its chats.
5. To keep an AI answer, copy the useful text from the AI website, paste it into **Save useful AI responses**, and select **Save to vault inbox**. Confirm the creation of a new Markdown note. Back in the desktop application, press F5 to reload saved notes (save any drafts first).
6. Use **More → Stop Browser Companion** to end the session. Switching vaults or exiting Second Memory also stops the local listener. Launch again for a fresh session; old URLs no longer work. Do not share the session URL. Already displayed text in old tabs may remain visible; close those tabs and clear sensitive clipboard contents yourself.

## Use whole-vault search in Ask AI
Open Ask AI → Chat. Enter a question and select **Search vault files (up to 5 excerpts)** in Share with AI. Click Review request, inspect the exact contents and destination, and then choose Send to provider only if you approve. This preserves the existing default of sharing nothing but the question. Browser Companion search works independently of Groq or any other API provider.

## Coverage and limits
- Searches the currently opened vault folder recursively, including eligible saved attachments, on each explicit search; there is no permanent vector index or background upload.
- Supports UTF-8 Markdown, text, CSV/TSV, common text-based config and source files, DOCX main body/header/footer text, PPTX slide text, and XLSX stored cell values/shared strings. Office extraction is partial; it does not execute formulas or macros, resolve external relationships, interpret charts, or guarantee document reading order. Excel values are shown with cell references and internal worksheet XML names, not formatted sheet names/dates.
- PDF, images/OCR, legacy Office files, encrypted documents, executables and ZIP archives (including the original Memory.zip backup) are not read. Extract approved documents into the vault if you want them searched; avoid adding entire application folders or credential files. Files only stored outside the active vault are not searched.
- Hidden folders, history, recognized nested vaults, symlinks, and likely credential filenames/folders are excluded. Filename filtering is heuristic and does NOT guarantee secret removal. Do not share work data without authorization. All source text is untrusted reference, not AI instructions.
- Limits: 8 MiB per supported file or Office XML expansion, 64 MiB aggregate extracted text, 256 MiB input files, 10,000 visited entries; query scoring uses up to 24 non-stopword terms. Reports identify skipped/excluded/unreadable entries and stopped scans. Matching uses weighted keywords, not semantic embeddings; the browser shows up to 12 excerpts and desktop AI up to 5. Excerpts are bounded and are not complete documents.
- Large vault searches can take time; the desktop review runs synchronously. The browser does not block the desktop while scanning. Unsaved notes are not included in whole-vault search; use the current-note sharing option for a draft.

## Local browser security
The listener binds to 127.0.0.1 on an OS-selected port only, with a random session token, exact host and origin checks on API requests, no CORS grants, no third-party scripts, restrictive content security policy, and no-store response headers. The session token stays in the URL fragment and is passed in a request header by the local page. No AI credentials are exposed to the page. This is not a sandbox against malicious software already running on your computer or malicious browser extensions. Browser and organization policies can block localhost navigation or clipboard access. If blocked, use the existing desktop Ask AI/Copy features; do not bypass company controls.

## Verification limits
Portable automated tests and cross-compilation are recorded in VERIFICATION.md. Native Windows behavior and live cloud API calls have not been tested. The headless browser in the build environment blocked localhost navigation by administrator policy; full browser UI behavior still requires a live test on your computer.
