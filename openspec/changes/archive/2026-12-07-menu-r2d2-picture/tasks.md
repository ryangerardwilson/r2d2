## 1. Picture

- [x] 1.1 Replace the figure in `internal/menu/droid.go` with the 24-line R2-D2, and blink the O
- [x] 1.2 Say so in this change's delta of "r2d2 opens the screens", keeping every existing scenario

## 2. Check

- [x] 2.1 Update `internal/menu/droid_test.go` for 24 lines, a width of 32, and the letters I, J, L, and O
- [x] 2.2 Run `GOWORK=off go test ./...`
- [x] 2.3 Run `c3po ast exec --root /home/ryan/OpenSource/r2d2 -- openspec validate menu-r2d2-picture --strict` and check its exit code
