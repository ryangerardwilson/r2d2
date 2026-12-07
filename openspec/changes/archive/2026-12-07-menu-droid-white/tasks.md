## 1. Paint

- [x] 1.1 Paint every line of the figure with `\x1b[1;97m` and stop the tick when the figure is whole

## 2. Check

- [x] 2.1 Test that a finished figure is one white and a further tick does not change it
- [x] 2.2 Run `GOWORK=off go test ./...`
- [x] 2.3 Run `c3po ast exec --root /home/ryan/OpenSource/r2d2 -- openspec validate menu-droid-white --strict`
