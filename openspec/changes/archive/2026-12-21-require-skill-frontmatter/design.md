## Context

`r2d2 skills` stages a draft and asks c3po to save it. Antigravity parses `SKILL.md` as YAML frontmatter and drops a file that starts with Markdown.

## Decisions

- Scaffold only a new draft. The operator fills `description` and the body in vim.
- Check the file after vim exits, before c3po save. An unchanged scaffold is a cancel, the same way an empty file used to be.
- Require a leading `---` fence, a YAML mapping, and non-empty `name` and `description`. Folded descriptions are valid.
- Do not require `name` to equal the folder name. Rename keeps the file bytes.
- c3po save is the store gate. The screen checks first so a refused save can keep the draft and say why.

## Risks

- An edit that strips frontmatter is refused, and the previous stored skill stays.
- Tests that treated any non-empty vim text as a skill must save a file with frontmatter.
