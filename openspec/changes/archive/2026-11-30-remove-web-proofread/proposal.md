## Why

`r2d2 web` runs the grok CLI before it saves an essay, a page, or a landing field, and a mark travels the work line while that runs. The saved text should be the text the operator wrote.

## What Changes

- Scope: text saves on the `r2d2 web` screen.
- An essay, a page, and a landing field are written as the operator saved them.
- The screen does not call `grok` and does not call `POST /api/v1/proof`.
- The work line says `saving`. There is no moving mark.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: text saves are written as typed. The grok proofread and its moving line are gone.

## Non-goals

- Deploying the site.
- The skills screen, which still refreshes plugins with the grok CLI.
- The browser admin. It already saves text as typed.

## Impact

- r2d2 `internal/web`. `proof.go` goes away.
- The installed `r2d2` binary keeps the proofread until this commit is installed.
