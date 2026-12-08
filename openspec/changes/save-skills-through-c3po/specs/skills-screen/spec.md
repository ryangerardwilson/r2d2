## MODIFIED Requirements

### Requirement: The skills screen commits as the owner and pushes main only

Every skill write the screen makes (add, update, rename, and remove) SHALL be a c3po operation that r2d2 calls, and r2d2 SHALL NOT run git for a write. Where this spec says r2d2 commits or pushes a skill, that commit and push SHALL be made by the c3po operation, and only for a skill whose tier is public. Every commit SHALL have the author and committer Ryan Gerard Wilson <98247320+ryangerardwilson@users.noreply.github.com>. A commit SHALL hold only the paths of that skill. The save SHALL push `main` to `origin/main` and SHALL NOT push another branch. It SHALL NOT force-push. When the push fails, the screen SHALL show the failure, the local commit SHALL stay, nothing SHALL be reset, stashed, or discarded, and r2d2 SHALL NOT refresh any host. When there is nothing to commit, the save SHALL NOT push and r2d2 SHALL NOT refresh any host.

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

- **WHEN** the operator adds, edits, renames, or removes a skill on the screen
- **THEN** r2d2 SHALL call the c3po skill operation for that write
- **AND** r2d2 SHALL NOT run git itself for it

## ADDED Requirements

### Requirement: A skill's tier decides where a save goes

Each skill SHALL carry a tier, public or private, as a field on the skill. The c3po save SHALL route from that field alone. A public save SHALL go to `https://github.com/ryangerardwilson/skills`. A private skill MUST NOT be written to that repository: not to its working copy, not to a commit, and not to a push.

#### Scenario: A private save stays out of the public repository

- **GIVEN** a skill whose tier is private
- **WHEN** the operator saves a change to it
- **THEN** no file of that skill SHALL be written to the skills repository's working copy
- **AND** no commit or push to that repository SHALL be made for it

#### Scenario: A public save goes to the skills repository

- **GIVEN** a skill whose tier is public
- **WHEN** the operator saves a change to it
- **THEN** the change SHALL be committed and pushed to `main` of the skills repository

### Requirement: A private name cannot shadow a public name

A skill name SHALL be unique across both tiers. A save or rename that would give a private skill the name of a public skill MUST be refused with a message, and nothing SHALL be written.

#### Scenario: A private skill takes a public name

- **GIVEN** a public skill named `deploy`
- **WHEN** the operator creates or renames a private skill to `deploy`
- **THEN** the screen SHALL say why
- **AND** nothing SHALL be written

### Requirement: Promotion to public is a separate action that shows a diff first

Moving a skill from private to public SHALL be a separate operator action on the screen. Before anything is written to the skills repository, the screen SHALL show the diff the promotion would make, and SHALL write only after the operator confirms. Declining SHALL write nothing. A save MUST NOT publish a private skill as a side effect.

#### Scenario: Promotion shows the diff first

- **GIVEN** a private skill
- **WHEN** the operator promotes it
- **THEN** the screen SHALL show the diff before any write
- **AND** nothing SHALL reach the skills repository until the operator confirms

#### Scenario: Declining a promotion writes nothing

- **WHEN** the operator promotes a private skill and declines at the diff
- **THEN** the skill SHALL stay private
- **AND** no commit or push SHALL be made

### Requirement: Agents cannot write skills and r2d2 launches none

The c3po skill write SHALL refuse an agent caller, and nothing SHALL be written. r2d2 MUST NOT launch an agent and MUST NOT ask the harness broker for a Session.

#### Scenario: An agent caller is refused

- **GIVEN** an agent running inside a harness sandbox
- **WHEN** it calls the c3po skill save
- **THEN** the save MUST be refused
- **AND** no skill SHALL change in either tier

#### Scenario: The screen starts no agent

- **WHEN** the operator uses `r2d2 skills`
- **THEN** r2d2 SHALL NOT start an agent
