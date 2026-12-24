> Inherited Edition 9 or earlier documentation. For Canvas and database changes in Edition 10, see `CANVAS_DATABASE_GUIDE.md`; that guide supersedes older limitations and menu labels.

# Second Memory — graph and linked-note guide

## The workspace

**Home** contains the existing overview, tasks, calendar, and templates. **Notes**
is the writing view. **Graph** is the large knowledge-map view. **Ask AI** opens
the retained configurable assistant. **More** contains appearance, vaults,
backups, and advanced view choices.

The file explorer stays on the left. On wider windows, Graph also has a right
panel for the color legend and connections of the currently open note. This
panel hides below 1050 logical client pixels rather than squeezing the graph.
The last main view is remembered. The existing “Open on Home at startup”
preference takes precedence. An older settings file with no saved main view
starts in Graph unless that Home preference is enabled.

## Organize notes

Click a folder arrow to expand or collapse it. Search finds notes even inside
collapsed folders. **Folder** creates a folder; nested names such as
`Projects/Research` are accepted. **+ New** creates an unsaved draft in the
selected folder. A title containing a full relative path, such as
`Projects/Research/My idea`, overrides that destination when first saved.

Folder structure comes directly from `Vault/notes` in legacy vaults, or from the selected root in root-Markdown vaults. No new database or import step is involved. Folder collapse state is saved per vault in application
preferences. Existing note titles remain read-only, as in Edition 7; rename,
move, deletion, and automatic link rewriting are not added in this release.

## Connect ideas

Type `[[` to open the note picker, or press **Ctrl+K**. Search, choose a note, and
press Enter to insert its full vault-relative title as a wikilink. Escape closes
the picker without discarding your text. When no saved note matches, the picker
can insert a link to the new name; it does not silently create a file.

For example, these two saved notes create a graph connection:

```markdown
# Project plan
Related research: [[Research notes]]
```

To follow a link, Ctrl+click it or place the caret inside it and press
**Ctrl+Enter**. A missing target offers to create a new draft. You still need to
save that draft. This action does not overwrite a matching existing file.

Common `[[Folder/Note]]`, `[[Note|Label]]`, `[[Note#Heading]]`, and inline Markdown
note links such as `[Label](Folder/Note.md)` are recognized. Relative Markdown
paths and URL-encoded spaces are supported. Heading suffixes resolve the target
note, but this release does not jump to a heading/block within it. Inline and
fenced code examples are excluded from link extraction. This is a lightweight
scanner, not a complete CommonMark or Obsidian parser; reference-style Markdown
links, YAML aliases, and all escaping edge cases are not implemented.

The connections list shows outgoing links (**TO**), backlinks (**FROM**), and
unresolved links (**MISSING**). Double-click a saved target to open it;
double-click a missing target to offer a new draft. The graph itself shows only
existing saved notes, not unresolved placeholders or attachment nodes.

## Explore the graph

Click a node to open the associated note. Drag a node to arrange it temporarily.
Drag empty space to pan. Scroll to zoom around the pointer. **Fit** returns the
visible graph to the window. Node positions are session-only; they are not
written into your Markdown files or saved across application restarts.

The layout uses real note links as springs and repulsion to separate notes.
More connected notes get larger nodes. Colors group notes by top-level folder,
by their first alphabetically sorted inline or supported frontmatter tag, or by a single color.
Hover highlights immediate neighbors and shows the title and connection count.
Labels are reduced on crowded maps and appear when you zoom in or hover.

**All notes / Nearby** changes between the whole vault and the current saved
note's neighborhood. Options lets you choose one, two, or three links of depth.
A new unsaved draft has no saved-note neighborhood.

The graph filter is independent from the file-explorer search:

| Filter | Behavior |
| --- | --- |
| `research` | Matches title or saved note content |
| `path:Work` | Matches the note's path/title |
| `tag:research` or `#research` | Matches inline and supported frontmatter tags, including nested tags |
| `path:Work tag:research` | Requires both conditions |

This deliberately small filter language is not the full Obsidian search syntax.
Inline hashtags and simple YAML frontmatter `tags: [one, two]` or block-list tags are recognized. General YAML and alias parsing are not implemented.
**Hide unlinked notes** excludes saved notes with no resolved connections.

Graph movement stops after its bounded layout pass. Hiding the graph pauses its
layout timer, and **Options → Pause layout motion** stops it immediately.
Panning, zooming, and manual dragging remain available while paused.

## Move between notes

**Ctrl+O** opens the quick switcher. **Ctrl+F** focuses file search. The editor's
back/forward buttons, or **Alt+Left / Alt+Right**, follow the session's reading
history. These are not independent editor tabs or independent unsaved buffers.
Switching between Notes, Graph, and Home retains the current editor draft.
Changing to another note continues to prompt about unsaved changes.

## Preserve your work

Saving is explicit: **Ctrl+S**. The graph indexes saved content, so save a new
link before expecting its connection to appear. Revision history, external-change
checks, vault backups, and restore-to-a-new-folder behavior are retained.

AI connections remain optional and separate from graph/navigation work. Merely
opening, searching, or organizing the graph does not make an AI API request.
See AI_SETUP.md for the existing request-review and credential-storage behavior.

## Keyboard reference

| Shortcut | Action |
| --- | --- |
| Ctrl+G | Toggle the full Graph / Notes view |
| Ctrl+O | Quick switcher |
| Ctrl+K | Insert note link |
| Ctrl+Enter | Follow the link at the caret |
| Ctrl+N / Ctrl+S | New note / Save |
| Ctrl+F / Ctrl+I | File search / AI assistant |
| Alt+Left / Alt+Right | Previous / next visited note |
| F1 | In-app guide |
| F5 | Refresh from disk |
| Graph: arrows | Pan |
| Graph: + / - | Zoom |
| Graph: 0 or Home | Fit |
| Graph: Space | Toggle layout pause |

Custom-drawn graph nodes are not a certified screen-reader-accessible control.
The file explorer and connections list provide alternate keyboard routes to
notes. Windows runtime, scaling, and assistive-technology testing remain needed.

## Vault Edition 9

See VAULT_GUIDE.md for opening existing vaults, starting a new vault, working with attachments, creating interoperable view files and folder-sync precautions.
