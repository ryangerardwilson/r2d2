## Why

While grok proofreads an essay, a page, or a landing field, the screen prints the static word `proofreading`. That wait can last a while, and the line looks frozen. The outcome is a white mark traveling through that gray line for as long as the proofread runs, then stopping.

## What Changes

- Scope: the `r2d2 web` work line, and only while the running job is a proofread.
- The line stays the word `proofreading` in gray, and a white mark moves through it.
- The mark stops when that job ends. Any other work line stays plain text.
- Keys keep working while the mark moves.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: the proofreading line moves while grok runs and stops when the proofread ends.

## Non-goals

- Deploying the site, or changing the site.
- Paint outside black, white, and gray.
- Animating a load, a plain save, a move, a delete, or the API key read.
- Proofreading a field that is not already proofread.

## Impact

- r2d2 `internal/web` work line and one worker tick.
- The installed `r2d2` binary keeps the static word until this commit is installed.
