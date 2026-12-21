## Why

Antigravity loads a skill only when `SKILL.md` starts with YAML frontmatter that names the skill and describes it. `r2d2 skills` currently opens a new skill as an empty file and saves whatever vim leaves, so a new skill can be published in a form Antigravity cannot parse.

## What Changes

- A new public or private skill opens in vim with YAML frontmatter: `name` set to the skill name, and an empty `description`.
- Add and update save a `SKILL.md` only when it starts with YAML frontmatter whose `name` and `description` are non-empty. Otherwise the screen says why, keeps the draft, and does not call c3po.
- Leaving a new draft unchanged from that scaffold adds nothing.
- r2d2 does not rewrite a valid file the operator saved.

## Capabilities

### Modified Capabilities

- `skills-screen`: a new skill starts with YAML frontmatter, and a save without that frontmatter is refused.

## Impact

- `internal/skills`: scaffold a new draft, and refuse a save whose `SKILL.md` lacks frontmatter.
- Version: minor, from 3.1.0 to 3.2.0. A save that used to succeed now fails when the file has no frontmatter.

## Non-goals

- Rename still keeps the file bytes.
- r2d2 does not invent a description for the operator.
- Existing stored skills are not rewritten by this change.
