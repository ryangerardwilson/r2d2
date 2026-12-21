## Why

`r2d2 skills` is the operator screen for public and private skills, but a saved skill is not placed where an agent looks. Agents discover `~/.agents/skills`. Private skills stay in nebula s3, which an agent cannot read, so the home and workspace context skills never load. Agents must not edit those files. The screen stays the operator path, and c3po stays the writer.

## What Changes

- Opening either skills list asks c3po to sync the discovery copies from the public checkout and the private store into `~/.agents/skills`.
- A skill write still goes through c3po. c3po publishes the discovery copy as part of that write. r2d2 does not write `~/.agents` itself and does not run the `c3po` command.
- A failed sync is shown on the screen. The stored skill is left as c3po wrote it.
- r2d2 requires the c3po release that exports that sync.

## Capabilities

### Modified Capabilities

- `skills-screen`: opening a list syncs the discovery copies, and r2d2 does not write `~/.agents` itself.

## Impact

- `internal/skills`: call the exported c3po sync when a list opens.
- `go.mod`: require the c3po version that exports sync.
- Version: minor, from 3.0.0 to 3.1.0.

## Non-goals

- r2d2 does not become a second writer of skill stores.
- Plugin refresh stays as it is.
- No skill text is edited.
