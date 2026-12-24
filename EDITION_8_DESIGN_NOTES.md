> Inherited Edition 9 or earlier documentation. For Canvas and database changes in Edition 10, see `CANVAS_DATABASE_GUIDE.md`; that guide supersedes older limitations and menu labels.

Historical design notes for Edition 8. The storage and interoperability limitations below were accurate for that edition; see VAULT_GUIDE.md and VERIFICATION.md for Edition 9 changes.

# Edition 8 — design audit and implemented changes

The starting point was the uploaded **SecondMemory_Simple_Edition_7.zip** and its
Go/Win32 source. The user's three Obsidian screenshots establish the direction:
a persistent file sidebar, a prominent dark network canvas, colored note groups,
and graph controls without turning the application into a dashboard-only tool.

This audit is based on source inspection. No native Windows screenshot or GUI
runtime verification is claimed.

## Five priorities

| Priority | Edition 7 limitation | Edition 8 implementation |
| --- | --- | --- |
| Make the knowledge map central | Graph was an optional narrow side pane under More. | Graph is a main navigation view with the center canvas and a responsive right inspector. The simple Notes view remains available. |
| Make relationships meaningful | Nodes used a predetermined circular/ring layout. | A bounded force-directed layout uses actual saved-note links, unique-neighbor node sizes, hover highlighting, and session-only dragging. |
| Organize a growing vault | A flat title list hid folder structure. | Collapsible folder navigation, empty-folder discovery, folder creation, nested note paths, and search across collapsed folders. |
| Make linking a daily workflow | The link button inserted a generic placeholder; unresolved links only showed a status message. | Typed-[[ and Ctrl+K picker, quick switcher, Ctrl+click/Ctrl+Enter activation, and confirmed missing-note drafts. |
| Keep control without clutter | Graph options were minimal and there was no reading history. | Graph filter, folder/inline-tag colors, one-to-three-hop local views, label/orphan/node-size options, back/forward navigation, and remembered view preferences. |

## Architecture retained

The executable remains native Go/Win32. There is no webview, Electron migration,
new package dependency, plugin runtime, or new database. Markdown files remain
under `Vault/notes`; attachments and revision history retain their directories.
Backup structure and the AI protocol and encrypted-profile formats are unchanged.

`ai.go`, `ai_windows.go`, `ai_store_windows.go`, `dashboard.go`, and all 34 existing
portable regression tests are unchanged from the uploaded Edition 7 source.
`vault.go` changes only the note resolver/link derivation functions, not saving,
backup, or restore formats. `workspace.go` adds optional preference fields and
uses the same resolver for outgoing links and backlinks.

The upgrade archive intentionally does not contain a Vault, settings file, or
real credentials. No original application archive was modified.

## Graph implementation

The force model and filtering are platform-independent and tested. Repulsion
uses a quadtree; link forces use deduplicated undirected display edges. The
native renderer buffers frames and reuses brushes and pens during each paint.
The timer is bounded, pauses while hidden/minimized, and can be manually paused.

The graph is derived from existing saved notes and their resolved connections.
It never adds fake nodes or invented edges to make a small vault look dense.
Layout positions are not persistent across restarts. Filters do not rewrite
notes. Inline tags are derived locally; no AI classification is performed.

The full-graph view keeps at least 380 logical pixels of main content throughout
the tested 680–2600-pixel client widths. The legend/connections inspector appears
at 1050 logical pixels and wider. Existing quiet writing-view geometry is kept.
These are geometry checks, not validation of rendered native-control dimensions.

## Deliberate limits

This is an Obsidian-inspired workflow, not feature parity or plugin compatibility.
There is no Obsidian Sync, Canvas/whiteboard, multi-document tab buffer system,
full Markdown renderer/live preview, automatic rename/move link rewriting,
attachment graph, YAML alias/tag parser, or full Obsidian query language.

The current-note/saved-note AI permissions, explicit request review, API-key
storage location, and offline non-AI workflows are not changed by this release.
Windows runtime rendering, input behavior, accessibility, credential operations,
and live cloud calls still require Windows-side verification.

## Primary behavior references

Obsidian Help — Graph view (nodes, connections, navigation, local depth, groups).
https://help.obsidian.md/plugins/graph

Obsidian Help — Internal links (wikilinks, Markdown links, folder paths).
https://help.obsidian.md/links

Obsidian Help — Backlinks (incoming references).
https://help.obsidian.md/plugins/backlinks

Microsoft Learn — EM_CHARFROMPOS (native edit-control mouse hit testing).
https://learn.microsoft.com/en-us/windows/win32/controls/em-charfrompos
