## 1. Spec

- [x] 1.1 Write the `r2d2` delta for offline/unsaved docs handling and validate `keep-unsaved-docs-offline` with `--strict`

## 2. Implementation

- [x] 2.1 Add `internal/docs/pending.go` for durable local outbox storage under `<data>/r2d2/docs/pending`
- [x] 2.2 Introduce `docStore` interface in `internal/docs/store.go` implemented by `s3Store`
- [x] 2.3 Update `internal/docs/model.go` and `internal/docs/run.go` for pending-aware open, listing, mutation guards, header/row indicators, automatic startup/periodic sync, and `s` key

## 3. Tests and Docs

- [x] 3.1 Add deterministic offline save, re-edit, offline listing, mutation guard, and sync tests in `internal/docs/pending_test.go`
- [x] 3.2 Update `README.md`, `AGENTS.md`, and help text for `r2d2 docs`

## 4. Verify and Archive

- [x] 4.1 Run `GOWORK=off go test ./...`
- [x] 4.2 Run `openspec validate keep-unsaved-docs-offline --strict --no-interactive` and archive the change

