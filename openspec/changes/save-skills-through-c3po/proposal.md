## Why

`r2d2 skills` clones https://github.com/ryangerardwilson/skills and runs git itself; no c3po operation backs the screen. The design note "c3po as an unshakeable harness" (8 December 2026) makes c3po the harness runtime and the one write path, and splits skills into two tiers: Public, stored in that GitHub repository, and Private, for skills that name internal systems, clients, or personal workflow and must never reach the public repository. Skills are rules, so an agent must not be able to write one. Nothing in the note is built.

## What Changes

- `r2d2 skills` stays the operator screen and opens a menu of two rows, Public and Private. j and k move, Enter and l open a row, h goes back, q quits, and the shortcuts stay behind `?`.
- Public is today's screen: the skills GitHub clone, `n`, Enter, `d`, `rn`, `rr`, and the host refresh after a push. It lists and writes only public skills and offers no private tier.
- Private lists the private skills. A private skill is one file, `s3://skills/private/<name>/SKILL.md`, kept by c3po in nebula s3. `n` creates one in vim, Enter edits it, `d` deletes it after `y`, and `rn` renames it; the list reloads after each. There is no push and no host refresh.
- Every skill write (add, update, rename, remove, promote) and the private list and get are exported `github.com/ryangerardwilson/c3po/skills` functions the screen calls in process. r2d2 does not run the `c3po` command or git for a write; `internal/archtest` fails a screen that execs `c3po`.
- A name lives in one tier: creating or renaming onto a name the other list holds is refused.
- `p` on the Private list promotes the selected skill: the diff first, `y` applies, `n` writes nothing. A promotion removes the private copy. A save never publishes a private skill.
- An agent caller is refused the skill write. r2d2 does not launch agents.

## Capabilities

### Modified Capabilities

- `skills-screen`: a Public and Private menu, writes through exported c3po functions in process, a one-file private skill, names unique across tiers, explicit promotion, and agent callers refused.

## Non-goals

- How private skills are versioned, and whether evals sit beside a skill, are open and are not chosen here. Where they are stored is decided: one object per skill in nebula s3 (c3po `adopt-harness-runtime`).
- The Coding skill edits the note asks for are operator work in the skills repository and are not done here. No SKILL.md is edited.
- Removing the host refresh after a push, or moving skill assembly to the launcher.

## Impact

Capability `skills-screen`, code in `internal/skills`. The c3po side is the c3po change `adopt-harness-runtime`, which makes skills read-only inside a sandbox, refuses a skill write from an agent caller, keeps a private skill as one SKILL.md, and exports `Save`, `Remove`, `Rename`, `List`, `Get`, and `Promote`. r2d2 requires the published c3po module with no `replace`, so it builds only once a c3po with `List` and `Get` is pushed and required.
