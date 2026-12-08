## Why

`r2d2 skills` clones https://github.com/ryangerardwilson/skills and runs git itself; no c3po operation backs the screen. The design note "c3po as an unshakeable harness" (8 December 2026) makes c3po the harness runtime and the one write path, and splits skills into two tiers: Public, stored in that GitHub repository, and Private, for skills that name internal systems, clients, or personal workflow and must never reach the public repository. Skills are rules, so an agent must not be able to write one. Nothing in the note is built.

## What Changes

- `r2d2 skills` stays the operator screen. Every skill write (add, update, rename, remove) is a c3po operation the screen calls; r2d2 does not run git for a write.
- The tier is a field on the skill. A public save goes to the skills GitHub repository under today's commit and push rules. A private skill is not written there.
- A name is unique across tiers: a private name cannot shadow a public name.
- Promotion from private to public is a separate operator action that shows a diff first. A save never publishes a private skill.
- An agent caller is refused the skill write. r2d2 does not launch agents.

## Capabilities

### Modified Capabilities

- `skills-screen`: writes go through c3po, skills carry a tier, names are unique across tiers, promotion is explicit, and agent callers are refused.

## Non-goals

- Where private skills are stored, how they are versioned, and whether evals sit beside a skill are open and are not chosen here.
- The Coding skill edits the note asks for are operator work in the skills repository and are not done here. No SKILL.md is edited.
- Key bindings for setting a tier or promoting a skill.
- Removing the host refresh after a push, or moving skill assembly to the launcher.

## Impact

Capability `skills-screen`. Tasks stay unchecked; no code changes in this change. The c3po side is the c3po change `adopt-harness-runtime`, which makes skills read-only inside a sandbox and refuses a skill write from an agent caller. Until the c3po save operation exists, the screen behaves as it does today.
