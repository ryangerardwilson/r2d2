## 1. Spec

- [x] 1.1 Validate with `c3po ast exec -- openspec validate proofread-line-moves --strict --no-interactive`

## 2. Screen

- [x] 2.1 While a proofread runs, paint a gray line that says `proofreading` and move a white mark through it. Stop the mark when the proofread ends. Leave every other work line plain. Keep the same sentence in `screens-paint-first-and-read-keep`.

## 3. Check

- [x] 3.1 `GOWORK=off go test ./internal/web/` in r2d2
- [x] 3.2 Validate `proofread-line-moves` again with `--strict --no-interactive`
- [x] 3.3 Validate `screens-paint-first-and-read-keep` with `--strict --no-interactive`
