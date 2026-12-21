## 1. Spec

- [x] 1.1 Write the skills-screen delta and validate `require-skill-frontmatter` with `--strict`

## 2. Screen

- [x] 2.1 Open a new skill with YAML frontmatter, discard an unchanged scaffold, and refuse a save without frontmatter
- [x] 2.2 Update the skills tests and help text

## 3. Verify

- [x] 3.1 `openspec validate require-skill-frontmatter --strict --no-interactive`
- [x] 3.2 `GOWORK=off go test ./internal/skills`
- [x] 3.3 Archive the change
