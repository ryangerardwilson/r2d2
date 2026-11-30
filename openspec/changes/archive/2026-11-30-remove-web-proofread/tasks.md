## 1. Spec

- [x] 1.1 Validate with `c3po ast exec -- openspec validate remove-web-proofread --strict --no-interactive`

## 2. Screen

- [x] 2.1 Save essays, pages, and landing fields as typed. Do not call grok. Remove the moving proofreading line. Keep the same sentence in `screens-paint-first-and-read-keep`.

## 3. Check

- [x] 3.1 `GOWORK=off go test ./internal/web/` in r2d2
- [x] 3.2 Validate `remove-web-proofread` and `screens-paint-first-and-read-keep` with `--strict --no-interactive`
