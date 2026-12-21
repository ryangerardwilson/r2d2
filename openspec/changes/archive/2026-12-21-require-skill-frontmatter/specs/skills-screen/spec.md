## MODIFIED Requirements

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
