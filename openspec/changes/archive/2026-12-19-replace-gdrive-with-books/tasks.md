## 1. Screens

- [x] 1.1 Add `r2d2 books` over bucket `books` and drop the gdrive screen
- [x] 1.2 Drop `gdrive.timer` from health

## 2. Check

- [x] 2.1 Validate with `openspec validate replace-gdrive-with-books --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/books ./internal/cli ./internal/screen ./internal/health`
