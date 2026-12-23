## MODIFIED Requirements

### Requirement: r2d2 lists the docs screen

`docs` SHALL be a screen, listed in `screen.Screens`, the menu, and `r2d2 help` right after `o`. `docs` SHALL run inside r2d2 and SHALL NOT go through the c3po screen package. `screen.Own` SHALL report `docs`, and `screen.Launch` SHALL reject it. `r2d2 docs help` SHALL print the keys and SHALL exit 0. An unknown extra argument SHALL exit 2.

The tree SHALL be the nebula s3 bucket `docs`, called in process through `github.com/ryangerardwilson/nebula/s3`. On open the screen SHALL make the bucket when it is missing. The object SHALL be the document. A document SHALL be only a `.md` or a `.xlsx` key, and the suffix match SHALL ignore case. A directory SHALL be the next segment of an object key. An empty directory SHALL be one marker object, `<prefix>/.dir`, which SHALL NOT be listed; a directory that holds only its marker SHALL still be listed. The screen SHALL NOT read or write `~/Documents`, SHALL NOT run a shell or `xdg-open`, and SHALL NOT add a bucket other than `docs`.

The screen SHALL paint its frame before the listing arrives. `j` and `k` SHALL move and SHALL wrap. `l` and right SHALL enter a directory or open a document. `h` and left SHALL go to the parent prefix, and at the root `h` SHALL stay. `a` SHALL ask for a document name, and SHALL refuse a name that does not end in `.md` or `.xlsx`, a name with a slash, and a name that already exists. `d` SHALL ask for one directory segment and SHALL write its marker; it SHALL refuse a slash, an empty name, and a segment that is not a legal key. `dd` SHALL delete the document, or the marker of an empty directory, and SHALL refuse a directory that still holds a document or a subdirectory. `r` SHALL rename the document or the directory with one new segment under the same rules; renaming a directory SHALL move every key under it. `m` SHALL move the document into an existing directory, or the root for an empty answer, and SHALL keep its file name. Rename and move SHALL use `Move` and SHALL NOT leave the old key. `dd`, `r`, and `m` SHALL refuse a document or directory that has unsaved local changes. `s` SHALL retry uploading unsaved local documents to nebula. `q` SHALL quit r2d2. `?` SHALL toggle the shortcut list, and while it is open `j` and `k` SHALL NOT move.

Opening a document SHALL copy it into a temp file under the system temp dir: from the pending local copy when one exists for that key, or otherwise by getting the object from nebula. A `.md` SHALL open in `$VISUAL`, then `$EDITOR`, then `vim`; a `.xlsx` SHALL open in `r2d2 xl <path>`. The screen SHALL wait. A non-zero exit SHALL leave the object and any pending local copy unchanged, SHALL remove the temp file, and SHALL say so. After a 0 exit, if the bytes did not change and no pending local copy exists, the screen SHALL remove the temp file without putting. Otherwise it SHALL put the temp file back to the same key. When the put succeeds, the screen SHALL remove any pending local copy and the temp file. When the put fails, the screen SHALL persist the edited file under `<data>/r2d2/docs/pending/<key>`, where `<data>` is `$XDG_DATA_HOME` when absolute and `~/.local/share` otherwise, SHALL remove the temp file only after that local copy is written, and SHALL keep the temp file and report its path if local persistence also fails. A failed get SHALL NOT create an object.

Pending unsaved documents SHALL be marked in the listing (both the document and any ancestor directory) and their count SHALL be shown in the header. Pending documents and their directories SHALL stay navigable even when remote listing fails offline. The screen SHALL automatically attempt to sync pending documents to nebula on open and periodically while open, and on demand with `s`, removing each local pending copy once its put succeeds.

#### Scenario: The menu lists docs

- **WHEN** the menu opens, or the operator runs `r2d2 help`
- **THEN** the screen list SHALL have a `docs` row after `o`

#### Scenario: A name that is not a document is refused

- **WHEN** the operator presses `a` and types `notes.txt`
- **THEN** the screen SHALL say the name must end in `.md` or `.xlsx`
- **AND** no object SHALL be put

#### Scenario: A directory marker is not a document

- **GIVEN** the bucket holds only `taxes/.dir`
- **WHEN** the root is listed
- **THEN** the listing SHALL show the directory `taxes`
- **AND** inside `taxes` the listing SHALL be empty

#### Scenario: A saved markdown file is put back

- **GIVEN** the bucket holds `notes.md`
- **WHEN** the operator opens it and the editor writes new text and exits 0
- **THEN** the object `notes.md` SHALL hold that text
- **AND** the temp file SHALL be gone

#### Scenario: An offline save keeps edits locally and syncs when online

- **GIVEN** the bucket holds `notes.md`
- **WHEN** the operator opens it, edits it, exits 0, and nebula is unreachable
- **THEN** the edited bytes SHALL be persisted under `<data>/r2d2/docs/pending/notes.md`
- **AND** the screen SHALL mark `notes.md` as unsaved and say how to retry
- **WHEN** the operator re-opens `notes.md` while still offline
- **THEN** the editor SHALL open with the local unsaved bytes instead of failing on get
- **WHEN** nebula becomes reachable again and sync runs (on open, retry tick, or `s`)
- **THEN** the object `notes.md` in nebula SHALL hold the edited bytes
- **AND** the pending local file SHALL be removed

#### Scenario: Unsaved documents block destructive mutations until synced

- **GIVEN** `taxes/plan.md` has unsaved local edits
- **WHEN** the operator attempts `dd`, `r`, or `m` on `plan.md` or `dd`/`r` on `taxes`
- **THEN** the operation SHALL be refused with a message naming unsaved changes
- **AND** the pending local file SHALL remain intact
