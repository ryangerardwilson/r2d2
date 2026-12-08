## 3. Credentials and shims

- [ ] 3.1 Check the host refresh (`grok plugin ...`, `claude plugin ...`, `codex plugin ...`) once the PATH shims route those names to the launcher (`GOWORK=off go test ./internal/skills`)

## 10. Harness repo

- [ ] 10.1 Reduce AGENTS.md to the App-repo template once the harness repo question is decided; the harness repo keeps no skills

## Skills (no slice in the note's build order)

- [ ] S.1 Call the c3po skill operation for add, update, rename, and remove, and drop the screen's own git writes
- [x] S.2 Show and set the tier on a skill; refuse a private name that a public skill holds
- [x] S.3 A promote action that shows the diff and writes only after the operator confirms
- [ ] S.4 Tests that a private save writes nothing to the skills repository and an agent caller is refused (`GOWORK=off go test ./...`)
