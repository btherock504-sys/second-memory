# Second Memory — Second Brain Edition 11

## Capture → organize → connect → retrieve

1. **Capture**: Home → Quick capture or Ctrl+Q. Enter text, then Save to inbox (Ctrl+Enter). Quick task (Ctrl+Shift+Q) treats each nonblank line as a new Markdown checkbox. Each capture creates a new file; it does not overwrite your current draft. Its filename contains a local timestamp and a sanitized portion of the first line. Duplicate filenames receive a suffix.
2. **Review**: Home → Inbox opens a searchable picker containing pending captures. Open a capture, edit it and save. When finished reviewing it, choose Note → Mark capture reviewed. The file remains in its folder, preserving links; the operation sets the simple Markdown property `secondmemory_reviewed: "yes"` and saves a revision. Use Note → Return capture to inbox to reverse this. A complex or ambiguous YAML property is rejected instead of reserializing it. Review status does not complete task checkboxes.
3. **Connect**: Home → Unlinked shows notes without incoming or outgoing resolved links to other notes. Link a note with `[[Note title]]` or Ctrl+K. Missing links and self-links do not count as resolved connections to another note. This queue does not automatically generate or edit links.
4. **Retrieve**: Home → Recently edited uses saved file modification timestamps, refreshed during normal vault reloads. Ctrl+O opens the note switcher; Ctrl+F searches; Graph shows actual saved relationships. Use More → Canvas and database for visual boards and structured tables.
5. **Ask**: configure an AI provider via More → AI connections. Ask AI → Relevant saved notes uses local keyword retrieval of up to five notes. For long notes, a bounded overlapping passage search chooses a contiguous excerpt with the most distinct question terms, marking omitted content. It is not semantic search or an embedding index. Review the exact text and provider endpoint before sending; no note content is included by default. No automatic file modifications or background AI calls.

## Branding

The supplied purple digital brain artwork is cropped and scaled proportionally into a transparent icon; no new logo artwork was generated. Seven PNG-backed icon resolutions are compiled into the executable. The header uses the same Windows icon resource and the original theme controls remain. The original supplied artwork, resized PNG, ICO, resource source generator and compiled resource are included. The Python generator requires Pillow only when regenerating the icon; the application itself has no new runtime dependency.

## Windows manual checks

- Verify Explorer, taskbar, titlebar and the app header show the new icon. Explorer may cache the prior icon when replacing an executable.
- Test narrow and wide windows and dark/light mode. Open Home and test keyboard navigation and scroll.
- Capture an idea while editing an unsaved note; verify the draft remains untouched. Test multiline capture, Ctrl+Enter, cancel, duplicate names and a read-only vault.
- Capture two tasks, check them in Home → Tasks, then mark the capture reviewed and return it to the inbox. Confirm history, note contents and graph links remain intact.
- Link an unlinked note and refresh; confirm the queue updates. Verify recently edited notes are ordered by disk modification time.
- Test live AI with a non-sensitive note, your own API key, and the approval preview. Confirm relevant late passages are selected. Windows credential storage and all existing Windows UI workflows still require runtime verification.
