## ADDED Requirements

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
