## Context

The design note "c3po as an unshakeable harness" (8 December 2026) is the source. Nothing in it is built. Its description of the other Apps came from their READMEs and AGENTS.md files on that date, not from the code. The shared names are Session, Step, Check, Lease, broker, and launcher. c3po, nebula, tesseract, and r2d2 stay Apps; c3po becomes the harness runtime. The note assumes the harness contract lives in its own repository; that is open. The c3po side is the c3po change `adopt-harness-runtime`.

Before this change `r2d2 skills` (`internal/skills`) kept a clone of `https://github.com/ryangerardwilson/skills` at `~/.local/share/r2d2/skills`, ran git itself, committed as Ryan Gerard Wilson, pushed `main`, and then refreshed the `r2d2-skills` plugin for Grok Build, Claude Code, and Codex. AGENTS.md says no c3po operation backs the screen. A first cut moved the writes behind `exec c3po skills ...`, which `internal/archtest` forbids; this change calls the exported c3po functions in process instead.

## Goals / Non-Goals

**Goals:**
- One write path: a skill write is an exported c3po function the screen calls in process, as other r2d2 screens do.
- Two tiers, each its own list under one menu, with unique names across them.
- Nothing reaches the public repository as a side effect of a save.
- An agent cannot write a skill.

**Non-Goals:**
- Choosing how private skills are versioned or where their evals live.
- Moving skill assembly into the launcher, or removing the host refresh.

## Decisions

- **The screen stays, the write moves.** `r2d2 skills` stays the operator screen. Add, update, rename, remove, and promote are `github.com/ryangerardwilson/c3po/skills` functions (`Save`, `Remove`, `Rename`, `Promote`, with `List` and `Get` for private) called in process. r2d2 never execs `c3po`; `internal/archtest` enforces that and is not weakened. The public tier keeps today's commit and push rules, so the MODIFIED requirements keep every living scenario.
- **Two menus.** `r2d2 skills` opens Public and Private. Public is today's screen over the clone and offers no private tier. Private is a list of the names c3po's `List --tier private` returns. One `model` type serves both lists with a tier field; only Public syncs the clone, refreshes hosts, and has `rr`, and only Private has `p`.
- **A private skill is one SKILL.md.** It is the object `s3://skills/private/<name>/SKILL.md`. The Private list gets it into a draft that holds only that file, opens vim, and has c3po save the draft; c3po refuses any other file. A private write makes no commit, no push, and no host refresh.
- **Names are unique across tiers,** so the skill an agent loads is never ambiguous. Each list asks c3po for the private names and reads the clone for the public ones before a create or rename.
- **Promotion is its own action** on the selected private skill, with the diff shown first. c3po's `Promote` reads the private skill from a directory, so the list gets it into a draft first. After `y` the commit is installed as a public write is and the private copy is removed.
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

- r2d2 requires the published c3po module and no `replace`. `List` and `Get`, and the private `Remove` and `Rename`, are in c3po's working tree, not in a published version, so r2d2 does not build until c3po is pushed and the require is moved to it.
- The Public list refuses a create or rename when c3po cannot list the private skills (nebula unreachable), since it cannot prove the name is free.
- The clone's own fetch and fast-forward stay in r2d2; only writes moved to c3po.

## Open

- Whether the harness contract lives in its own repo or inside c3po. The note assumes its own repo.
- How private skills are versioned, given that public ones get history from git.
- Whether evals for a skill are stored beside it in the same tier.
- Which program keeps the working copy at `~/.local/share/r2d2/skills` once c3po makes the commits. The note does not say.
- How the host refresh's `claude`, `codex`, and `grok` plugin commands behave once the shims route those names to the launcher. The note does not say.
