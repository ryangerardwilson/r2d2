## Why

When editing a document in `r2d2 docs` finishes without an internet connection, `s3.Put` fails and `open` deletes the temporary file on return. The operator's edits are lost, and there is no local recovery or retry path to get them saved to nebula once connectivity returns.

## What Changes

- Skip `s3.Put` when the editor exits 0 without changing the file and no pending local edit exists for that key.
- When `s3.Put` fails after an edit, durably save the edited document into `<data>/r2d2/docs/pending/<key>` (`$XDG_DATA_HOME` if absolute, otherwise `~/.local/share`) via an atomic write, and only remove the temp copy once persisted. If even local persistence fails, keep the temp copy and report its path.
- Mark documents and directories with unsaved local edits in the listing and show the unsaved count in the title bar. Show pending entries even when offline listing fails.
- Re-opening a document that has an unsaved local copy opens that local copy instead of fetching the stale remote object.
- Sync pending documents back to nebula automatically on screen open, periodically while the screen stays open, and on demand with `s`. Remove each local pending copy once its `s3.Put` succeeds.
- Refuse `dd`, `r`, and `m` on a document or directory that has unsaved local edits until synced.

## Capabilities

### Modified Capabilities

- `r2d2`: offline/failed-save durability, pending visibility, and automatic/manual sync on the `docs` screen.

## Impact

- `internal/docs`: add local pending outbox, interface boundary for the S3 backend, pending-aware open/list/mutate/view, automatic startup and periodic sync, and `s` key.
- `README.md` and `AGENTS.md`: document pending local saves and `s` sync for `r2d2 docs`.
- Version: minor, from 3.3.0 to 3.4.0 (adds the `s` shortcut, local pending outbox under `<data>/r2d2/docs/pending`, and refuses destructive mutations on unsaved entries).

## Non-goals

- Offline creation (`a`), deletion (`dd`), rename (`r`), or move (`m`) of remote documents.
- Three-way merge or conflict resolution against concurrent remote edits.
- Storing anything under `~/Documents`.
