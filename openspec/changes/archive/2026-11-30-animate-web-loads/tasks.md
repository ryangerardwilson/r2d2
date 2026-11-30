## 1. Spec

- [x] 1.1 Copy "The admin screen uses the site API" from `openspec/specs/r2d2/spec.md` into this change as MODIFIED, with every scenario, and add the loading sentences and scenarios
- [x] 1.2 Add the same sentences and scenarios to that requirement in `openspec/changes/screens-paint-first-and-read-keep/specs/r2d2/spec.md`, keeping every sentence already there

## 2. Screen

- [x] 2.1 Draw the comet in `internal/web/comet.go` with looptab's gray, bright, and reset sequences
- [x] 2.2 Handle the 90 millisecond tick in `Update`: one tick chain while a read is queued, none on an idle screen; `Init`, `finish`, `leave`, and a write's worker command stay unwrapped
- [x] 2.3 Put the comet after the words on the work line while a read is queued
- [x] 2.4 Show the comet in a list that has not arrived while its read is queued; store an essay list that arrived empty as an empty list

## 3. Check

- [x] 3.1 Test the moving monochrome comet, the empty essay list, the plain write line, and `j` during a load in `internal/web/comet_test.go`
- [x] 3.2 Run `GOWORK=off go test ./...`
- [x] 3.3 Run `c3po ast exec -- openspec validate animate-web-loads --strict`
- [x] 3.4 Run `c3po ast exec -- openspec validate screens-paint-first-and-read-keep --strict`
