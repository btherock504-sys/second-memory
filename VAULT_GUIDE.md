> Inherited Edition 9 or earlier documentation. For Canvas and database changes in Edition 10, see `CANVAS_DATABASE_GUIDE.md`; that guide supersedes older limitations and menu labels.

# Vault Edition 9 — vaults and file management

The simple Home / Notes / Graph / Ask AI / More interface is unchanged. Vault
commands live under More → Vault and backups, and recent vaults have their own
submenu under More.

## Choose a vault type

Existing Second Memory vaults remain in the legacy structure:

```
Vault/
  notes/
  attachments/
  history/
```

A new starter vault or an explicitly opened Markdown folder uses the root:

```
My Knowledge/
  Home.md
  01 - Personal/
  02 - Work/
  03 - Development/
  04 - Learning/
  05 - Bible Study/
  06 - Projects/
  07 - Resources/
  99 - Archive/
  attachments/
  Views/               # created when exporting a view
  .secondmemory/       # layout.json and history/
  .obsidian/           # only if already present / created by Obsidian
```

Open legacy vaults using **Open existing vault**. To work directly in another
Markdown folder, use **Open Markdown / Obsidian folder** and select its root.
Existing conventional `.obsidian` folders can also be detected automatically.
The app creates its own support directories and, for explicit root setup, a
layout marker. It does not relocate existing files or rewrite `.obsidian`.
A folder with both legacy `notes` and `history` directories is conservatively
treated as legacy unless an existing root marker indicates otherwise. No
conversion is performed. Avoid nesting vaults; the explicit root setup rejects
known parent vaults. Hidden folders, attachment directories in root mode, and
recognized nested root vaults are excluded from note indexing.

**Create starter vault** requires an empty folder. It makes eight category
folders and a Home Markdown note. No artificial graph nodes or personal data
are inserted. The folder chooser can create a new folder. Each vault has its
own graph data and remembered last note and folder-collapse state; appearance,
graph options, and AI profiles are application-level settings, not plugins.

## Attachments and properties

Note → Attach a file copies a regular file into attachments/ and appends a
relative Markdown link. Existing names receive a numbered suffix instead of
being overwritten. Common image formats use Markdown image syntax. Note →
Link an existing vault file uses an existing path without another copy. Save
the note afterward. More → Vault and backups → Browse vault files searches
non-Markdown files, including images, PDFs, audio, Canvas and Bases. Choose a
file to reveal it in Explorer. The picker shows up to 250 matches at a time;
filter the list if necessary. Ctrl+click or Ctrl+Enter on a supported local
attachment link also reveals it. Files are deliberately not executed by the app.

Markdown properties remain in their original text. Simple YAML frontmatter
`tags: [work, research]` and `tags:` followed by `- work` items are used by
graph colors and tag filters, alongside inline hashtags. No general YAML
parser, property form, or embedded media player is included.

## Canvas and Bases interoperability

More → Vault and backups → Export knowledge graph as Canvas creates
`Views/Knowledge graph.canvas` with actual saved note paths and resolved edges
using JSON Canvas 1.0. Nodes are laid out in a grid; it is not an editable
native whiteboard or an exact snapshot of the force graph. A numbered file
is created on subsequent exports.

Create notes table (.base) creates `Views/Notes table.base`, a YAML table
configuration showing name, status and tags. Legacy mode scopes it to notes/.
It is intended for compatible applications, not a native dynamic table in
Second Memory. Both formats remain preserved as regular files during backups.

Format references:
- JSON Canvas 1.0: https://jsoncanvas.org/spec/1.0/
- Obsidian Bases syntax: https://obsidian.md/help/bases/syntax
- Obsidian storage: https://obsidian.md/help/data-storage

## Syncing and practical tips

Select a local folder maintained by a separate sync service if desired. Use
that service's offline availability setting so the files are actually present.
Close or save the editor before another device edits the same note, then press
F5 after the sync client finishes. There is no sync engine, conflict resolver,
cloud authorization or background file watcher in Second Memory. Manual refresh
reloads from disk and prompts for unsaved edits. A concurrent external write can
still race with saving; avoid simultaneous edits and maintain backups.

Use More → Vault and backups → Create backup to make a ZIP outside the vault.
Restore to a new folder. Backup includes regular files and empty directories,
including `.obsidian` if present. This may contain third-party private settings.
It does not include Second Memory's API profiles stored separately in Windows
LocalAppData. Existing restore size limits apply (512 MiB per file, 2 GiB total).
Keep separate backups of larger media vaults and verify restoration yourself.
