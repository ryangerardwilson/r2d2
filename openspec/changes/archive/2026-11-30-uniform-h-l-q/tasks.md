## 1. Spec

- [x] 1.1 Validate `uniform-h-l-q` with `c3po ast exec -- openspec validate uniform-h-l-q --strict --no-interactive`

## 2. Keys

- [x] 2.1 `h` goes back, `l` opens or runs the row, and `q` quits r2d2 on the menu, web, health, looptab, skills, and rec.
- [x] 2.2 Keep the new looptab sentence in `screens-paint-first-and-read-keep`.

## 3. Check

- [x] 3.1 `GOWORK=off go test ./...` in r2d2
- [x] 3.2 Validate `uniform-h-l-q` and `screens-paint-first-and-read-keep` with `--strict --no-interactive`
