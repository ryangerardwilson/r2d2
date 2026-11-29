## 1. Spec

- [x] 1.1 Validate with `c3po ast exec -- openspec validate proofread-with-grok --strict --no-interactive`

## 2. Site

- [x] 2.1 Remove the xAI proofread, `POST /api/v1/proof`, and `XAI_API_KEY` from the site. Essay saves keep `checkEssayText`.

## 3. r2d2

- [x] 3.1 Proofread an essay, a page, and a landing text field with the grok CLI before the site write. Do not call `POST /api/v1/proof`.
- [x] 3.2 Leave links, photo paths, photos, the weekly slot, API keys, and empty text unproofed. A failed proofread does not write.

## 4. Check

- [x] 4.1 `GOWORK=off go test ./...` in `Apps/ryangerardwilson`
- [x] 4.2 `GOWORK=off go test ./internal/web/` in r2d2
- [x] 4.3 Validate `proofread-with-grok` again with `--strict --no-interactive`
