## 3. Credentials and shims

- [ ] 3.1 Check the host refresh (`grok plugin ...`, `claude plugin ...`, `codex plugin ...`) once the PATH shims route those names to the launcher (`GOWORK=off go test ./internal/skills`)

## 10. Harness repo

- [ ] 10.1 Reduce AGENTS.md to the App-repo template once the harness repo question is decided; the harness repo keeps no skills

## Skills (no slice in the note's build order)

- [x] S.1 Call the exported c3po skills functions in process for add, update, rename, remove, and promote, and drop the `exec c3po` and the screen's own git writes
- [x] S.2 Open a menu of Public and Private; Public offers no private tier, and neither list takes a name the other holds
- [x] S.3 `p` on the Private list shows the diff of the selected skill and writes only after `y`, then removes the private copy
- [x] S.5 The Private list creates, edits, deletes, and renames one SKILL.md through c3po `List`, `Get`, `Save`, `Remove`, and `Rename`, with no push and no host refresh
- [ ] S.4 Tests that a private save writes nothing to the skills repository and an agent caller is refused (`GOWORK=off go test ./...`); blocked until a c3po with `List` and `Get` is published and required
