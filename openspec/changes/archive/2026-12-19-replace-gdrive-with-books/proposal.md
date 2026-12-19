## Why

Books lived on Google Drive through `r2d2 gdrive`. They now live in the nebula s3 bucket `books`, the same way documents live in `docs`.

## What Changes

- **BREAKING** `gdrive` is not a screen. `r2d2 gdrive` exits 2.
- `books` is a screen after `docs`. The object in bucket `books` is the book, and a book is a `.pdf`.
- `r2d2 health` no longer checks `gdrive.timer`.
- Version: major. `r2d2 gdrive` used to open a screen and now fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: `gdrive` leaves the menu and `books` joins it.
- `health`: `gdrive.timer` is not a check.

## Impact

- Code: `internal/books`, screen list, CLI, health catalog, README.
