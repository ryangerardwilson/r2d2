# skills-screen Specification

## Purpose
r2d2 skills edits the shared skills for Claude Code, Grok Build, and Codex in a clone of ryangerardwilson/skills and pushes each change to main, which every host installs as the one r2d2-skills plugin.
## Requirements
### Requirement: r2d2 skills keeps a clone of the skills repository

`r2d2 skills` SHALL keep a working copy of `https://github.com/ryangerardwilson/skills` at `~/.local/share/r2d2/skills`. The working copy SHALL NOT live under `~/.config/`. The skills SHALL be the directories under `plugins/r2d2-skills/skills/` that hold a `SKILL.md`. When the working copy is missing, or is an empty directory, r2d2 SHALL clone it. When it is that repository, r2d2 SHALL fetch `origin`. When the worktree is clean, HEAD is `main`, and `main` has no unpushed commits, r2d2 SHALL fast-forward `main` to `origin/main`. When the worktree is dirty, `main` has unpushed commits, or HEAD is not `main`, r2d2 SHALL NOT change the worktree, SHALL NOT reset, stash, or discard anything, and SHALL show that state. When the directory exists and is not that repository, r2d2 SHALL NOT delete or change it, SHALL show an error, and SHALL NOT open a writable list. Git SHALL run with prompts off.

#### Scenario: A missing clone is cloned

- **GIVEN** `~/.local/share/r2d2/skills` does not exist
- **WHEN** the operator opens `r2d2 skills`
- **THEN** r2d2 SHALL clone the repository there
- **AND** the screen SHALL list its skills

#### Scenario: A dirty worktree is left in place

- **GIVEN** the working copy has an uncommitted change
- **WHEN** the screen opens or the operator presses `r`
- **THEN** the change SHALL still be there
- **AND** `main` SHALL NOT move
- **AND** the screen SHALL say the worktree is dirty

#### Scenario: Another directory is refused

- **GIVEN** `~/.local/share/r2d2/skills` holds files that are not the skills repository
- **WHEN** the operator opens `r2d2 skills`
- **THEN** those files SHALL stay
- **AND** the screen SHALL show an error
- **AND** `n`, Enter, and `d` SHALL NOT write

### Requirement: The skills screen lists, creates, edits, and deletes skills

On a terminal, `r2d2 skills` SHALL list the skills by name. `j` and `k` SHALL move and SHALL wrap. `g` and `G` SHALL jump to the first and last skill. An empty list SHALL leave the cursor in place and SHALL say `no skills`. The screen SHALL NOT write shortcut text until `?`, and a second `?` SHALL hide it. `h` SHALL leave the screen. `q` SHALL quit r2d2. The screen SHALL paint only in black, white, and gray.

`n` SHALL ask for a name. A name SHALL be lowercase letters, digits, and hyphens, SHALL NOT start or end with a hyphen, and SHALL be at most 64 characters. While that prompt is open, the screen SHALL show a steady block cursor in the cell immediately after the characters typed so far, and SHALL hide the cursor when the prompt closes. A bad name or a name that already exists SHALL be rejected with a message, SHALL NOT write a file, and SHALL leave the screen up. A good name SHALL write a draft `SKILL.md` whose first lines are YAML frontmatter with `name` set to that skill name and an empty `description`, and SHALL open it in vim. When vim exits and the file is unchanged from that draft, r2d2 SHALL remove the draft and SHALL NOT commit. When vim exits and the file changed, r2d2 SHALL save it only when `SKILL.md` starts with YAML frontmatter whose `name` and `description` are non-empty. A file that fails that check SHALL NOT be saved, the draft SHALL stay, and the screen SHALL say why. A saved file SHALL be exactly the text vim left. r2d2 SHALL NOT rewrite a valid file.

Enter and `l` SHALL open the selected `SKILL.md` in vim. When the file changed, r2d2 SHALL save it only when `SKILL.md` starts with YAML frontmatter whose `name` and `description` are non-empty, and the saved file SHALL be exactly the text vim left. A file that fails that check SHALL NOT be saved, the draft SHALL stay, and the screen SHALL say why. When it did not change, r2d2 SHALL NOT commit.

`d` SHALL ask for a confirmation. `y` SHALL remove the skill directory and commit `Remove <name>`. Any other key SHALL cancel and leave the list as it was.

`rn` SHALL ask for a new name of the selected skill. The field SHALL start as the current name, and a steady block cursor SHALL sit immediately after the characters typed so far. The name rules are the same as `n`. Esc SHALL cancel and SHALL NOT move the directory. The same name SHALL NOT commit. A good new name SHALL move the directory, SHALL keep the file bytes as they were, and SHALL commit `Rename <old> to <new>`.

`rr` SHALL fetch and fast-forward `main` when the worktree is clean, HEAD is `main`, and there are no unpushed commits, and SHALL otherwise say why it did not. `r` followed by any other key SHALL cancel.

A missing vim SHALL say `vim is not on PATH`, SHALL NOT write a file, and SHALL leave the screen up. Writes SHALL be off when HEAD is not `main`.

The same frontmatter rule SHALL apply to a private add and a private update.

#### Scenario: The name prompt uses a block cursor

- **WHEN** the operator presses `n`
- **THEN** a steady block cursor SHALL sit immediately after `new skill: `
- **WHEN** the operator types `ab`
- **THEN** the block cursor SHALL sit immediately after `ab`
- **WHEN** the operator presses Esc
- **THEN** the cursor SHALL be hidden

#### Scenario: A new skill is added

- **WHEN** the operator presses `n`, types `deploy`, presses Enter, and saves the file in vim
- **THEN** `plugins/r2d2-skills/skills/deploy/SKILL.md` SHALL be exactly the text saved in vim
- **AND** a commit `Add deploy` SHALL be pushed to `main`
- **AND** the list SHALL show `deploy`

#### Scenario: A bad or taken name is rejected

- **WHEN** the operator types `Deploy`, `-deploy`, or the name of a skill that exists
- **THEN** the screen SHALL say why
- **AND** no file SHALL be written
- **AND** the screen SHALL stay up

#### Scenario: An edit commits only a change

- **WHEN** the operator presses Enter on `deploy` and quits vim without a change
- **THEN** no commit SHALL be made
- **WHEN** the operator presses Enter again and saves a change
- **THEN** a commit `Update deploy` SHALL be pushed to `main`

#### Scenario: A skill is renamed

- **WHEN** the operator presses `r` then `n` on `deploy`, changes the name to `ship`, and presses Enter
- **THEN** the directory SHALL be `ship`
- **AND** the file bytes SHALL be unchanged
- **AND** a commit `Rename deploy to ship` SHALL be pushed to `main`

#### Scenario: Rename cancel keeps the skill

- **WHEN** the operator presses `r`, then `n`, then Esc
- **THEN** the directory SHALL stay
- **AND** no commit SHALL be made

#### Scenario: A skill is removed

- **WHEN** the operator presses `d` on `deploy` and then `y`
- **THEN** the directory SHALL be gone
- **AND** a commit `Remove deploy` SHALL be pushed to `main`

#### Scenario: Cancel keeps the skill

- **WHEN** the operator presses `d` and then `n`
- **THEN** the skill SHALL stay
- **AND** no commit SHALL be made

#### Scenario: The empty list

- **GIVEN** no skill exists
- **WHEN** the screen opens
- **THEN** the screen SHALL say `no skills`
- **AND** `j` and `k` SHALL leave the cursor in place

#### Scenario: A new skill opens with frontmatter

- **WHEN** the operator presses `n`, types `deploy`, and presses Enter
- **THEN** the draft vim opens SHALL start with YAML frontmatter
- **AND** that frontmatter SHALL set `name` to `deploy`
- **AND** `description` SHALL be empty

#### Scenario: A save without frontmatter is refused

- **WHEN** the operator saves a new or edited `SKILL.md` that has no YAML frontmatter, or whose `description` is empty
- **THEN** the skill SHALL NOT be saved
- **AND** the screen SHALL say why
- **AND** the draft SHALL stay

### Requirement: The skills screen commits as the owner and pushes main only

Every commit SHALL have the author and committer Ryan Gerard Wilson <98247320+ryangerardwilson@users.noreply.github.com>. A commit SHALL hold only the paths of that skill. r2d2 SHALL push `main` to `origin/main` and SHALL NOT push another branch. r2d2 SHALL NOT force-push. When the push fails, the screen SHALL show the failure, the local commit SHALL stay, r2d2 SHALL NOT reset, stash, or discard anything, and r2d2 SHALL NOT refresh any host. When there is nothing to commit, r2d2 SHALL NOT push and SHALL NOT refresh any host.

#### Scenario: A refused push keeps the commit

- **GIVEN** the remote refuses the push
- **WHEN** the operator adds a skill
- **THEN** the screen SHALL say the push failed
- **AND** the local `main` SHALL keep the `Add <name>` commit
- **AND** no host refresh command SHALL run

#### Scenario: An empty commit refreshes nothing

- **GIVEN** a save leaves the skill's paths unchanged
- **WHEN** r2d2 commits
- **THEN** no push SHALL run
- **AND** no host refresh command SHALL run

### Requirement: r2d2 skills explains itself off a terminal

`r2d2 skills help` SHALL print the skills help and SHALL exit 0. When stdin or stdout is not a terminal, `r2d2 skills` SHALL print the same help and SHALL exit 0 without cloning. `--resume <id>` SHALL be accepted. Other arguments SHALL exit 2.

#### Scenario: A pipe prints the help

- **WHEN** `r2d2 skills` runs with stdout on a pipe
- **THEN** the text SHALL name `r2d2 skills` and `~/.local/share/r2d2/skills`
- **AND** the command SHALL exit 0

### Requirement: A push installs the skills for every host before the screen says pushed

After a push of `main` succeeds, r2d2 SHALL refresh the installed `r2d2-skills` plugin for Grok Build, Claude Code, and Codex, in that order. Add, update, rename, and remove SHALL all refresh the same way. For Grok Build, r2d2 SHALL run `grok plugin marketplace update skills` and then `grok plugin update r2d2-skills`. For Claude Code, r2d2 SHALL run `claude plugin marketplace update skills` and then `claude plugin update r2d2-skills@skills -y`. For Codex, r2d2 SHALL run `codex plugin marketplace upgrade skills` and then `codex plugin add r2d2-skills@skills --json`. These commands SHALL run with stdin closed, and their output SHALL NOT be painted over the screen.

A host's refresh SHALL succeed only when every directory where that host installed the plugin holds under `skills/` exactly the files of `plugins/r2d2-skills/skills/` at the commit just pushed, byte for byte, with no file missing and none extra. For Grok Build those directories SHALL be the `r2d2-skills` entry in `~/.grok/installed-plugins/registry.json` whose marketplace source or git URL is the skills repository. The directory SHALL be that entry's `path` joined with its git `subdir` when the subdir is set, and, when the entry is local, also its `source_path`. For Claude Code it SHALL be the `installPath` of `r2d2-skills@skills` in `plugins/installed_plugins.json` under the Claude Code config directory. For Codex it SHALL be the `installedPath` that `codex plugin add` printed. A command that exits 0 and leaves the old tree SHALL be a failure. A missing CLI, a plugin that is not installed, and a failed command SHALL each be a failure for that host and SHALL NOT be skipped.

The status SHALL say `pushed` only after all three hosts succeed, and SHALL then name the three hosts. When any host fails, the status SHALL be an error that names each failed host and its error, SHALL NOT say `pushed`, and SHALL NOT say the skill is installed. A failed refresh SHALL NOT roll back the commit or the push. r2d2 SHALL NOT edit a host's cache directory by hand, SHALL NOT change another plugin or marketplace, and SHALL NOT change host settings.

#### Scenario: A push installs for every host

- **GIVEN** the push of `Add deploy` succeeds
- **WHEN** Grok Build, Claude Code, and Codex each refresh and hold `deploy/SKILL.md` as it was pushed
- **THEN** the status SHALL start `pushed Add deploy`
- **AND** the status SHALL name Grok Build, Claude Code, and Codex
- **AND** while any refresh runs the status SHALL NOT say `pushed`

#### Scenario: A removed skill leaves every host

- **WHEN** the operator removes `deploy` and the push succeeds
- **THEN** each host's installed `skills/` SHALL NOT hold `deploy/SKILL.md`

#### Scenario: A failed refresh names the host and keeps the push

- **GIVEN** the push of `Add deploy` succeeds
- **WHEN** `claude plugin update r2d2-skills@skills -y` fails
- **THEN** the status SHALL be an error that names Claude Code and the command's error
- **AND** the status SHALL NOT say `pushed`
- **AND** `origin/main` and the local `main` SHALL keep `Add deploy`
- **AND** Grok Build and Codex SHALL still be refreshed

#### Scenario: A refresh that leaves the old files fails

- **GIVEN** the push of `Add deploy` succeeds
- **WHEN** a host's commands exit 0 and its installed `skills/` does not hold `deploy/SKILL.md`
- **THEN** the status SHALL name that host and `deploy/SKILL.md`
- **AND** the status SHALL NOT say `pushed`

#### Scenario: A missing host CLI is a failure

- **GIVEN** `codex` is not on PATH
- **WHEN** a push succeeds
- **THEN** the status SHALL name Codex and say `codex is not on PATH`
- **AND** the status SHALL NOT say `pushed`

### Requirement: Opening a skills list syncs the discovery copies

When the operator opens the Public list or the Private list, r2d2 SHALL call the exported c3po skills sync with the skills checkout the screen already keeps. That sync SHALL publish each public and private skill into `~/.agents/skills` and SHALL remove a discovery copy whose skill is gone. r2d2 SHALL NOT write `~/.agents` itself, SHALL NOT run the `c3po` command, and SHALL NOT treat the discovery copy as the source of a later edit. A sync failure SHALL be shown on the screen, and the list SHALL still open from the store.

#### Scenario: Opening the private list publishes the private skills

- **GIVEN** the private store holds `root` and `~/.agents/skills/root` does not exist
- **WHEN** the operator opens the Private list
- **THEN** `~/.agents/skills/root/SKILL.md` SHALL match the stored skill
- **AND** the list SHALL show `root`

#### Scenario: A sync failure is shown and the list still opens

- **GIVEN** c3po sync fails
- **WHEN** the operator opens the Public list
- **THEN** the screen SHALL show the failure
- **AND** the list SHALL still show the public skills

