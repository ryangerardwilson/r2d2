## Context

`r2d2 docs` keeps documents in the nebula `docs` S3 bucket over SSH. Previously, `model.open` created a temp directory with `defer os.RemoveAll(dir)`, fetched the remote object, ran the editor, and called `s3.Put`. If the operator lost internet connectivity while editing, `s3.Put` failed, `open` showed an error and returned, and `defer os.RemoveAll(dir)` destroyed the edited file.

## Design

### Local Pending Outbox (`internal/docs/pending.go`)

- One owning type, `outbox`, handles all reads and writes of pending unsaved documents under `<data>/r2d2/docs/pending`, where `<data>` is `$XDG_DATA_HOME` when absolute and `~/.local/share` otherwise.
- Each pending document mirrors its validated S3 key path (`<root>/<key>`), written atomically via temp file + `0600` chmod + rename, keeping edits inspectable and recoverable outside `/tmp` and never touching `~/Documents`.
- `outbox` validates keys before touching disk, lists pending keys, and prunes empty parent directories when a pending file is removed after sync.

### Store Boundary (`internal/docs/store.go`)

- `model` depends on a narrow `docStore` interface (`ensure`, `list`, `create`, `mkdir`, `remove`, `rename`, `move`, `get`, `put`), implemented by `s3Store` over `github.com/ryangerardwilson/nebula/s3`.
- Tests wrap `s3Store` against a temp `S3_ROOT` to simulate offline failures and reconnection deterministically without real SSH or network calls.

### Open, List, Mutate, and Sync (`internal/docs/model.go`)

- Before editing or mutating, any in-flight background sync is cancelled and drained via `stopSync()` so background uploads never race local edits.
- `open` copies from `outbox` if a pending copy already exists for `key`; otherwise it fetches from nebula. On a 0 exit, unchanged bytes with no pending copy skip `put` and clean up. On changed bytes (or an existing pending copy), `open` attempts `store.put`. On success, it removes any pending copy and reloads. On failure, it saves to `outbox`, refreshes pending state, and reports a plain-language message distinguishing offline/unreachable failures (`s3.Unreachable` or `context.DeadlineExceeded`) from other errors. If even `outbox.save` fails, the temp directory is preserved and its path is shown.
- `listed` merges pending keys into the visible directory listing, including when remote listing fails offline, so pending docs remain navigable and editable offline.
- `view` shows `<n> unsaved` in the header and `unsaved` beside any pending document or directory containing pending documents.
- `remove`, `rename`, and `move` refuse entries with pending unsaved changes so local edits cannot be orphaned.
- `startSync(manual)` runs asynchronously on screen open (when pending files exist), on a periodic retry tick (`10s` default) while pending files remain, and immediately when the operator presses `s`. It stops early on offline/unreachable errors and triggers a reload and status update when any document syncs.
