## Why

`r2d2 web` paints at once and reads the API key and each list in the background. While a read runs, the frame only says `reading the API key` or `loading`, and nothing on it moves, so a slow read looks like a hung screen. A list that has not arrived prints `no essays`, `no pages`, or `no keys`, which reads as an empty site. An essay list that arrived empty is stored as nil, so the screen cannot tell it from a list not read yet.

## What Changes

- While a read is in the queue (the API key read, or a load of the essays, the landing page, the pages, or the API keys), a tick every 90 milliseconds moves a loading mark. The ticks stop when no read is queued.
- The mark is a gray track of middle dots with three bright dots that travel and wrap. It uses the sequences looptab paints with: `ESC[90m`, `ESC[1;97m`, and `ESC[0m`. No color.
- The mark follows the words on the work line. The words stay `reading the API key` and `loading`, with `, N more`, and they are on the first frame before any tick.
- A list that has not arrived shows the mark instead of `no essays`, `no pages`, `no keys`, or the landing screen's `loading`, while a read for it is queued.
- A list that has arrived stays on the screen during a refresh. An essay list that arrived empty is stored as an empty list, so it says `no essays`.
- Keys stay live. `h`, `l`, and `q` do not change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: the requirement "The admin screen uses the site API" gains the loading mark.

## Impact

- Code: `internal/web/comet.go` (new), `internal/web/update.go`, `internal/web/work.go`, `internal/web/view.go`, `internal/web/model.go`
- Tests: `internal/web/comet_test.go` (new)
- Specs: this change's delta, and the same sentences and scenarios in `openspec/changes/screens-paint-first-and-read-keep/specs/r2d2/spec.md`, so archiving that change later does not drop the mark.
- No new module. The web screen still does not import lipgloss.

## Non-goals

- No mark for saving, moving, deleting, or revoking. Those work-line words stay plain, with no escape sequence.
- No change to `h`, `l`, or `q`.
- No `grok` call and no `POST /api/v1/proof`.
- No change to the c3po screens, the site, or the skills screen.
- Neither this change nor `screens-paint-first-and-read-keep` is archived here.
