# Second Memory — Canvas & Database Edition 10

## Open the new workspaces

The main navigation is unchanged: Home · Notes · Graph · Ask AI · More.
Choose **More → Canvas and database**. The new workspaces are resizable native Windows windows that share the application's light or dark theme.

## Interactive Canvas

1. Choose **New blank Canvas**, or **Create Canvas from graph** to start with your saved notes and their links. The program creates a uniquely named `.canvas` file in `Views/` and opens it.
2. Click **+ Text card** to create an idea. Edit its text in the right panel and click **Apply text**. **+ Group** adds a labeled visual region.
3. Select a saved note on the right and click **Add selected note**. File cards show a saved note excerpt when available. Select a Markdown file card and click **Open note** to return to the note editor (the Canvas closes after any save/discard prompt).
4. Drag a card to move it. Drag the bottom-right corner to resize it. Drag empty space to pan; use the mouse wheel to zoom. **Fit** fits ordinary boards to the available viewport.
5. Select a source card, click **Connect**, then click a destination card. **Remove link** uses the same two-card interaction. Esc cancels connection mode. You can also click an exposed connection and use **Delete**.
6. **Color** cycles six preset colors and the default. **Delete** removes the card and its Canvas connections; it never deletes the original Markdown note.
7. Click **Save** or press Ctrl+S. Closing an edited board prompts you to save or discard. To reopen it, use **Open Canvas** or browse the vault files. If an external editor changed the Canvas file, saving is blocked to avoid overwriting that version.

Canvas data uses the same JSON `nodes` and `edges` structure as Edition 9's Canvas export. Existing valid text, file, group and link cards are read. Link URLs are displayed as text, not fetched. Unknown fields on retained cards, connections, and the document are preserved semantically. Saving reformats JSON; it does not promise byte-for-byte preservation after edits. Unsupported card types display a placeholder. Group movement does not move contained cards automatically. Rich Markdown rendering, embedded media, undo/redo, link-card creation and full Obsidian Canvas feature parity are not included. Limits: 8 MB per view, 2,000 cards, 8,000 edges, bounded card geometry.

## Native notes database

Choose **Notes database** to open a live table of saved Markdown notes. There is no duplicate note database: every row points to an existing file in your current vault. Unsaved note drafts are not included.

Columns: Name · Folder · Status · Tags · Custom property. Enter a property name (for example `priority`, `due`, or `project`) to show a simple frontmatter scalar. Tags combine recognized frontmatter and inline tags. Unsupported complex YAML values appear empty rather than being guessed. Sorting is case-insensitive text sorting (not numeric or date-aware).

Type ordinary words or combine filters:

- `status:open`
- `tag:research`
- `path:Work`
- `prop:high`
- `status:open path:Work`

Filters are case-insensitive substring matches; spaces combine terms with AND. Click a column header or the Sort button to choose a sort column. Toggle Ascending/Descending to reverse order. **Refresh** rereads saved notes from the vault. Select a row, then **Open note** (or double-click the row) to edit the Markdown source in the main editor.

To update a status, select a row, enter a simple single-line status, and click **Set status**. This writes the Markdown `status` property and keeps a previous revision. It does not change other ordinary properties or note content. Mixed line endings, complex status values, ambiguous frontmatter keys and externally changed notes are rejected. A dirty main editor for the same note must be saved or discarded before editing its status from the database. Edit complex properties in the Markdown editor instead.

**Save view** stores filter, sorting direction, column selection and sort column in a native `.smdb` JSON definition in `Views/`. Multiple independent saved views can be created by reopening Notes database and saving again. The program generates unique filenames; you can rename files in Explorer while the view is closed. Open saved database reloads the definition against current Markdown files. A view is not a static copy of the note rows. Status changes are saved immediately when Set status succeeds; filter/sort changes are saved only when Save view is clicked.

The Edition 9 generated starter `.base` configuration can be opened in the native table. Save view creates a separate `.smdb` file instead of modifying `.base`. Arbitrary Obsidian `.base` formulas, relationships, calculated columns, custom query language, card/kanban layouts and arbitrary YAML editing are not implemented. Other `.base` files remain untouched; open a native Notes database instead. This is not a full Obsidian Bases runtime.

## File safety and offline operation

Canvas and native database definitions live inside the vault and are included by the existing vault backup mechanism. Both work entirely offline. AI connection settings, the Markdown graph, tasks, calendars, existing notes, and vault layouts retain their Edition 9 architecture. Do not sync simultaneous edits to the same file. The external-change checks are not distributed locks; concurrent writes between checking and saving are still possible.

## Windows manual test checklist

The executable is cross-compiled, not run on Windows in the build environment. Before using an important vault, try a copy:

- [ ] Open a new Canvas, add two cards, move and resize them, connect, color, save and reopen.
- [ ] Add a saved note card, open it in Notes, and ensure the note file was not changed by Canvas edits.
- [ ] Open a graph-generated Canvas and test zoom, pan, fit, selection, and deletion.
- [ ] Open the notes database, filter, sort, change the custom property, save, close and reopen.
- [ ] Set a simple status and check Markdown and Note history.
- [ ] Try light/dark themes and narrower windows; verify keyboard navigation.
- [ ] Modify a saved Canvas or note externally while open; confirm the stale save is rejected.
- [ ] If using Obsidian, check generated Canvas files there on a copied vault.

Windows rendering, mouse and keyboard interaction, accessibility, real Obsidian interoperability, DPAPI credential storage and cloud AI connectivity are unverified. The executable is unsigned.
