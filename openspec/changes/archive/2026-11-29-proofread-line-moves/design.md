## Context

`r2d2 web` runs saves on one worker. An essay save, a page save, and a non-blank landing prose field label themselves `proofreading`. The work line prints that label under the status. The worker does not tick. Screen paint is black, white, or gray: reset, bold, bright white, gray, and reverse.

## Goals / Non-Goals

**Goals:**

- While the running job is a proofread, a white mark travels through a gray line that still says `proofreading`.
- The mark stops when the running job is no longer a proofread.
- Keys keep moving the screen. The tick does not call grok or the site.

**Non-Goals:**

- A site change or a deploy.
- Animation on any other label.
- Paint beyond the screen's black, white, and gray sequences.

## Decisions

- `proofing` is true only when the worker is running and the head job labels itself `proofreading`. A queued proofread behind another job is not animated.
- `startNext` batches a 100ms `tea.Tick` with the job command when the job is a proofread. `pulse` starts at 0, so the mark starts at the left of the line.
- Each tick carries a generation id. `Update` ignores a tick whose id is not current, and a tick that arrives when the screen is not proofing, and that tick does not schedule another. `finish` advances the id when the next job is not a proofread, so a tick already in flight dies. A following proofread takes a new id inside `beginPulse` and is not advanced a second time.
- The line is the word `proofreading`, one space, and a run of middle dots. The head cell is bright white and reversed, so a letter stays readable and a space or a dot is a white block. The cells beside it are bold. The rest are gray. The queue suffix `, N more` stays plain text after the line.
- `Init` still starts only the API key read. That job is not a proofread, so opening the screen does not tick.

## Risks / Trade-offs

- [A tick scheduled before the job ends can still arrive.] → The generation id drops it, and that tick does not schedule another.
- [Help hides the work line.] → The mark keeps its place and shows again when help closes, as the work line does today.
- [The installed binary is unchanged until install.] → Quit and reopen `r2d2 web` after the next install.
