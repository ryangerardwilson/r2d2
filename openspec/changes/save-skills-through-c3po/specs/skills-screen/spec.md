## MODIFIED Requirements

### Requirement: The skills screen lists, creates, edits, and deletes skills

On a terminal, `r2d2 skills` SHALL open the menu of two rows, Public and Private (see "r2d2 skills is a menu of Public and Private"). This requirement is the Public list. It SHALL list the public skills by name. `j` and `k` SHALL move and SHALL wrap. `g` and `G` SHALL jump to the first and last skill. An empty list SHALL leave the cursor in place and SHALL say `no skills`. The list SHALL NOT write shortcut text until `?`, and a second `?` SHALL hide it. `h` SHALL go back to the menu. `q` SHALL quit r2d2. The screen SHALL paint only in black, white, and gray. The Public list SHALL list and write only public skills: it SHALL NOT offer a private tier, and `p` SHALL do nothing there.

`n` SHALL ask for a name. A name SHALL be lowercase letters, digits, and hyphens, SHALL NOT start or end with a hyphen, and SHALL be at most 64 characters. While that prompt is open, the screen SHALL show a steady block cursor in the cell immediately after the characters typed so far, and SHALL hide the cursor when the prompt closes. A bad name, a name that already exists, or a name a private skill holds SHALL be rejected with a message, SHALL NOT write a file, and SHALL leave the screen up. A good name SHALL write a draft `SKILL.md` whose first lines are YAML frontmatter with `name` set to that skill name and an empty `description`, and SHALL open it in vim. When vim exits and the file changed, the c3po save SHALL commit `Add <name>` only when `SKILL.md` starts with YAML frontmatter whose `name` and `description` are non-empty, and the saved file SHALL be exactly the text vim left. A file that fails that check SHALL NOT be saved. When the file is unchanged from the draft, r2d2 SHALL remove the draft and SHALL NOT call c3po.

Enter and `l` SHALL open a draft of the selected `SKILL.md` in vim. When the file changed, the c3po save SHALL commit `Update <name>` only when `SKILL.md` starts with YAML frontmatter whose `name` and `description` are non-empty, and the saved file SHALL be exactly the text vim left. When it did not change, r2d2 SHALL NOT call c3po.

`d` SHALL ask for a confirmation. `y` SHALL have c3po remove the skill directory and commit `Remove <name>`. Any other key SHALL cancel and leave the list as it was.

`rn` SHALL ask for a new name of the selected skill. The field SHALL start as the current name, and a steady block cursor SHALL sit immediately after the characters typed so far. The name rules are the same as `n`. Esc SHALL cancel and SHALL NOT move the directory. The same name SHALL NOT commit. A good new name SHALL have c3po move the directory, keep the file bytes as they were, and commit `Rename <old> to <new>`.

`rr` SHALL fetch and fast-forward `main` when the worktree is clean, HEAD is `main`, and there are no unpushed commits, and SHALL otherwise say why it did not. `r` followed by any other key SHALL cancel.

A missing vim SHALL say `vim is not on PATH`, SHALL NOT write a file, and SHALL leave the screen up. Writes SHALL be off when HEAD is not `main`.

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

- **WHEN** the operator types `Deploy`, `-deploy`, the name of a public skill that exists, or the name of a private skill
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

### Requirement: The skills screen commits as the owner and pushes main only

Every skill write the screen makes, in either list, SHALL be an exported `github.com/ryangerardwilson/c3po/skills` function that r2d2 calls in process: `Save`, `Remove`, `Rename`, and `Promote`, with `List` and `Get` for the private list. r2d2 SHALL NOT run the `c3po` command, and `internal/archtest` SHALL fail a screen that does. r2d2 SHALL NOT run git for a write. Where this spec says r2d2 commits or pushes a skill, that commit and push SHALL be made by the c3po function, and only for a public skill. Every commit SHALL have the author and committer Ryan Gerard Wilson <98247320+ryangerardwilson@users.noreply.github.com>. A commit SHALL hold only the paths of that skill. The save SHALL push `main` to `origin/main` and SHALL NOT push another branch. It SHALL NOT force-push. When the push fails, the screen SHALL show the failure, the local commit SHALL stay, nothing SHALL be reset, stashed, or discarded, and r2d2 SHALL NOT refresh any host. When there is nothing to commit, the save SHALL NOT push and r2d2 SHALL NOT refresh any host.

#### Scenario: A refused push keeps the commit

- **GIVEN** the remote refuses the push
- **WHEN** the operator adds a public skill
- **THEN** the screen SHALL say the push failed
- **AND** the local `main` SHALL keep the `Add <name>` commit
- **AND** no host refresh command SHALL run

#### Scenario: An empty commit refreshes nothing

- **GIVEN** a save leaves the skill's paths unchanged
- **WHEN** the c3po save runs
- **THEN** no push SHALL run
- **AND** no host refresh command SHALL run

#### Scenario: A write goes through c3po

- **WHEN** the operator adds, edits, renames, or removes a skill in either list
- **THEN** r2d2 SHALL call the exported c3po skills function for that write in process
- **AND** r2d2 SHALL NOT run the `c3po` command
- **AND** r2d2 SHALL NOT run git itself for it

## ADDED Requirements

### Requirement: r2d2 skills is a menu of Public and Private

On a terminal, `r2d2 skills` SHALL open a menu of two rows, Public and Private. `j` and `k` SHALL move. Enter and `l` SHALL open the selected row's list. `h` SHALL go back, and `q` SHALL quit r2d2. The menu SHALL NOT write shortcut text until `?`. In either list, `h` SHALL come back to the menu and `q` SHALL quit r2d2. Public SHALL be the list over the skills repository clone, with its host refresh after a push. Private SHALL be the list of private skills.

#### Scenario: The menu opens either list

- **WHEN** the operator opens `r2d2 skills`
- **THEN** the screen SHALL show the rows Public and Private
- **WHEN** the operator presses Enter on Public
- **THEN** the screen SHALL list the public skills
- **WHEN** the operator presses `h`
- **THEN** the menu SHALL show again
- **WHEN** the operator presses `j` and then `l`
- **THEN** the screen SHALL list the private skills

#### Scenario: q quits from the menu or a list

- **WHEN** the operator presses `q` on the menu or in either list
- **THEN** r2d2 SHALL quit

### Requirement: A private skill is one SKILL.md written through c3po

A private skill SHALL be one file, the object `s3://skills/private/<name>/SKILL.md` that c3po keeps in nebula s3. The Private list SHALL show the names c3po's private `List` returns. `n` SHALL ask for a name, write an empty `SKILL.md` in a draft directory outside the working copy, open it in vim, and, when the file is not empty, have c3po save the draft, which holds only that `SKILL.md`. Enter and `l` SHALL have c3po `Get` the selected skill's `SKILL.md` into a draft, open it in vim, and have c3po save it when it changed. `d` SHALL ask for a confirmation, and `y` SHALL have c3po remove the skill. `rn` SHALL ask for a new name with the same rules as `n`, and a good new name SHALL have c3po rename it. After a save, a remove, or a rename, the list SHALL reload from c3po. A refused save SHALL keep the draft and say where it is. A private write SHALL NOT write to the skills repository's working copy, SHALL NOT commit or push, and SHALL NOT refresh any host.

#### Scenario: A private save stays out of the public repository

- **GIVEN** a private skill
- **WHEN** the operator saves a change to it
- **THEN** no file of that skill SHALL be written to the skills repository's working copy
- **AND** no commit or push to that repository SHALL be made for it
- **AND** no host refresh command SHALL run

#### Scenario: A public save goes to the skills repository

- **GIVEN** a public skill
- **WHEN** the operator saves a change to it in the Public list
- **THEN** the change SHALL be committed and pushed to `main` of the skills repository

#### Scenario: The private list writes one SKILL.md through c3po

- **WHEN** the operator presses `n` in the Private list, types `notes`, and saves text in vim
- **THEN** c3po SHALL save a draft that holds only `SKILL.md` as the private skill `notes`
- **AND** the list SHALL reload and show `notes`
- **WHEN** the operator presses Enter on `notes` and saves a change
- **THEN** c3po SHALL get `notes` into a draft first and then save the change
- **WHEN** the operator renames `notes` to `runbook` with `rn`
- **THEN** c3po SHALL rename it and the list SHALL show `runbook`
- **WHEN** the operator presses `d` and then `y`
- **THEN** c3po SHALL remove `runbook` and the list SHALL reload

### Requirement: A name lives in one tier

A skill name SHALL exist in at most one of the two lists. Creating or renaming a skill in either list onto a name the other list holds MUST be refused with a message, and nothing SHALL be written. The Public list SHALL learn the private names from c3po's private `List`; when that fails, the Public list SHALL refuse the name and say why.

#### Scenario: A private skill takes a public name

- **GIVEN** a public skill named `deploy`
- **WHEN** the operator creates or renames a private skill to `deploy`
- **THEN** the screen SHALL say why
- **AND** nothing SHALL be written

#### Scenario: A public skill takes a private name

- **GIVEN** a private skill named `notes`
- **WHEN** the operator creates or renames a public skill to `notes`
- **THEN** the screen SHALL say why
- **AND** nothing SHALL be written

### Requirement: Promotion to public is a separate action that shows a diff first

`p` in the Private list SHALL promote the selected private skill. The screen SHALL sync the working copy, have c3po `Get` the skill into a draft, and show the diff c3po's `Promote` prints, which writes nothing. `y` SHALL have c3po promote it with apply, which commits `Promote <name>` and pushes `main`; the pushed commit SHALL be installed for every host as a public write is, and then c3po SHALL remove the private copy so the name lives in one tier. `n` SHALL write nothing and keep the skill private. A save MUST NOT publish a private skill as a side effect.

#### Scenario: Promotion shows the diff first

- **GIVEN** a private skill
- **WHEN** the operator presses `p` on it
- **THEN** the screen SHALL show the diff before any write
- **AND** nothing SHALL reach the skills repository until the operator presses `y`

#### Scenario: Declining a promotion writes nothing

- **WHEN** the operator presses `p` on a private skill and then `n` at the diff
- **THEN** the skill SHALL stay private
- **AND** no commit or push SHALL be made

#### Scenario: A promotion moves the name to public

- **WHEN** the operator presses `p` on `notes` and then `y`
- **THEN** `Promote notes` SHALL be pushed to `main`
- **AND** the private skill `notes` SHALL be removed

### Requirement: Agents cannot write skills and r2d2 launches none

The c3po skill functions SHALL refuse an agent caller, and nothing SHALL be written. r2d2 MUST NOT launch an agent and MUST NOT ask the harness broker for a Session.

#### Scenario: An agent caller is refused

- **GIVEN** an agent running inside a harness sandbox
- **WHEN** it calls a c3po skill write
- **THEN** the write MUST be refused
- **AND** no skill SHALL change in either tier

#### Scenario: The screen starts no agent

- **WHEN** the operator uses `r2d2 skills`
- **THEN** r2d2 SHALL NOT start an agent
