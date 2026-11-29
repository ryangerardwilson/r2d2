## Why

The site proofreads an essay with the xAI API before it is saved, in the browser admin and at `POST /api/v1/proof`. That check belongs in r2d2, where the text is saved, and it should use the grok CLI.

## What Changes

- The site saves the title and body it was given. It no longer calls `https://api.x.ai/v1/responses`, and `POST /api/v1/proof` is gone. `XAI_API_KEY` is no longer read.
- Saving an essay, a page, or a landing text field in `r2d2 web` runs `grok` first and writes the corrected text. A URL, a portrait or cover path, a photo, the weekly slot, and an API key are saved as typed.
- A failed proofread does not write the site. An empty text field is saved without calling grok.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `r2d2`: text saves are proofread with the grok CLI. The screen does not call the site proof route.

## Non-goals

- Deploying nebula-rgw.
- Proofreading skill files, photos, the weekly slot, API key names, or links.
- Calling `api.x.ai` from r2d2.

## Impact

- Site: `proof.go`, the admin save handlers, `POST /api/v1/proof`, and `XAI_API_KEY` in config.
- r2d2: `internal/web` essay, page, and landing saves.
- The installed `r2d2` binary keeps the old proof route until this commit is installed.
