## 1. Droid

- [x] 1.1 Draw the original droid in `internal/menu/droid.go`: at most 16 lines, at most 36 runes, no letters
- [x] 1.2 Reveal one line per 70 ms tick from the top down, then blink only the photoreceptor every 420 ms, handled in `Update`
- [x] 1.3 Paint with muted, active, and reset only; keep the screen rows plain; center by the terminal width and drop droid lines from the bottom when the height is short

## 2. Facts

- [x] 2.1 Read c3po, nebula, tesseract, and omarchy versions, the last Omarchy change from the pacman log, and the hardware line in one background command with replaceable readers and a 2 second timeout per command
- [x] 2.2 Show the r2d2 version on the first frame and the other rows when the facts arrive, dim and centered as a block

## 3. Check

- [x] 3.1 Test the draw, the blink, live keys during a tick, `h`, the facts on the view, missing facts, centering, and a short terminal in `internal/menu`
- [x] 3.2 Run `GOWORK=off go test ./...`
- [x] 3.3 Run `c3po ast exec --root /home/ryan/OpenSource/r2d2 -- openspec validate menu-droid --strict` and check its exit code
