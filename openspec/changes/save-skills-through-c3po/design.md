## Context

The design note "c3po as an unshakeable harness" (8 December 2026) is the source. Nothing in it is built. Its description of the other Apps came from their READMEs and AGENTS.md files on that date, not from the code. The shared names are Session, Step, Check, Lease, broker, and launcher. c3po, nebula, tesseract, and r2d2 stay Apps; c3po becomes the harness runtime. The note assumes the harness contract lives in its own repository; that is open. The c3po side is the c3po change `adopt-harness-runtime`.

Today `r2d2 skills` (`internal/skills`) keeps a clone of `https://github.com/ryangerardwilson/skills` at `~/.local/share/r2d2/skills`, runs git itself, commits as Ryan Gerard Wilson, pushes `main`, and then refreshes the `r2d2-skills` plugin for Grok Build, Claude Code, and Codex. AGENTS.md says no c3po operation backs the screen. This change proposes that the writes move behind c3po.

## Goals / Non-Goals

**Goals:**
- One write path: a skill write is a c3po operation the screen calls, as other r2d2 screens call exported c3po functions in process.
- Two tiers that differ only in where they are stored, with unique names across them.
- Nothing reaches the public repository as a side effect of a save.
- An agent cannot write a skill.

**Non-Goals:**
- Choosing where private skills are stored, how they are versioned, or where their evals live.
- Key bindings for a tier or a promotion.
- Moving skill assembly into the launcher, or removing the host refresh.

## Decisions

- **The screen stays, the write moves.** `r2d2 skills` stays the operator screen. Add, update, rename, and remove become a c3po operation. The public tier keeps today's commit and push rules, so the MODIFIED requirement keeps both of its scenarios.
- **Tier is a field.** The save routes from the tier alone. Public goes to the GitHub repository. The note says the private tier is stored in nebula; which nebula store is open, so the requirement only says a private skill is never written to the public repository.
- **Names are unique across tiers,** so the skill an agent loads is never ambiguous.
- **Promotion is its own action** with the diff shown first.
- **Agents are refused.** Skills are rules, and rules are out of the agent's reach. Inside a sandbox the skills directory is read-only and the skill write is refused for an agent caller (c3po `adopt-harness-runtime`). r2d2 launches no agent.
- **No secrets in either tier.** A private skill is unpublished, not protected. Credentials stay in nebula crypt.
- **The Coding skill edits are operator work.** The note asks for two edits to the Coding skill: a step 0 that exits to a Harness skill for harness paths, and DC-6 and DC-8 scoped to App paths so they stop flagging harness Markdown. They belong in the skills repository and are the operator's to make. This change does not make them and edits no SKILL.md.

## Repository versus the note

Read from the code, the living spec, and AGENTS.md on 8 December 2026:
- The note says at session start the launcher places the public and private skills into the agent's skills directory, read-only. Today r2d2 installs the public skills by pushing and then running each host's plugin update. This change does not remove that refresh.
- The host refresh runs `grok plugin ...`, `claude plugin ...`, and `codex plugin ...`. Once PATH shims make `claude`, `codex`, and `grok` resolve to `c3po claude`, `c3po codex`, and `c3po grok`, those commands go through the launcher. The note does not say how a plugin command passes through the shim.
- The living `skills-screen` spec says "r2d2" commits in several places. The MODIFIED requirement reads each of those as the c3po operation r2d2 calls, rather than rewriting the list and create requirement.
- The note's data model adds a Skill entity (id, name, tier, content hash), and each Session records the skill hashes it was given. That is the c3po direction, not a requirement here.

## Not yet verified

These are the note's assumptions that touch this screen. None is a requirement.
- Each agent runs correctly with a read-only install and locked settings files. Self-update is expected to fail inside and is done from outside.
- Each agent's non-interactive mode works under the shim.

## Risks / Trade-offs

- Until the private store is decided, a private skill has nowhere to go, so the private tier cannot ship before that decision.
- A second write path that runs git outside c3po would break the one-write-path rule; the screen's own git calls must go when the c3po operation lands.

## Open

- Whether the harness contract lives in its own repo or inside c3po. The note assumes its own repo.
- Which nebula store holds private skills. nebula s3 fits files; the note does not assume it.
- How private skills are versioned, given that public ones get history from git.
- Whether evals for a skill are stored beside it in the same tier.
- Which program keeps the working copy at `~/.local/share/r2d2/skills` once c3po makes the commits. The note does not say.
- How the host refresh's `claude`, `codex`, and `grok` plugin commands behave once the shims route those names to the launcher. The note does not say.
