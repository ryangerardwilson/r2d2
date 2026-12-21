# Design: add-l337-screen

- `internal/l337screen` opens `memory.LoadConfig()` + `memory.Open(cfg)` directly in process.
- On a non-terminal or `help`, `r2d2 l337` prints its help text and exits 0.
- On a terminal, Bubble Tea lists all `l337` Markdown entries grouped by scope (`global` and `workspaces/...`), previews the selected file, opens files in `$VISUAL`/`$EDITOR`/`vim` and writes edits back via `eng.WriteFile` (updating FTS5 and pushing to `nebula s3`), deletes on `d` + `y`, syncs on `s`, harvests on `H`, and dreams on `D`.
- `internal/health/catalog.go` tracks `s3://backups/l337.sqlite` as a `skippable` backup entry.
