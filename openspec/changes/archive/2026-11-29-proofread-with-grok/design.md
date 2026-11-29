## Context

The site's `proofread` posts the essay to `https://api.x.ai/v1/responses` with model `grok-4.7`. The browser admin does this before `queueNew` and `queueEdit`. `POST /api/v1/proof` does it for r2d2, and `saveEssay` calls that route. A 404 or 405 saves the original essay. Any other proof error does not save. Pages and landing fields are not proofread. `checkEssayText` is local validation and stays.

`grok --prompt-file` with `--json-schema` and `--output-format json` prints a JSON object whose `structuredOutput` is the corrected fields. The CLI also copies that object into `text`.

## Goals / Non-Goals

**Goals:**

- The site no longer contacts the xAI API to proofread.
- r2d2 proofreads essay, page, and landing prose with the grok CLI before the site write.
- The instruction stays the spelling-and-grammar rule: keep voice, meaning, markdown, breaks, names, and punctuation, and leave a clear sentence alone.
- A failed grok run does not write the site.

**Non-Goals:**

- A deploy of the site.
- Proofreading links, photo paths, the weekly slot, or API keys.

## Decisions

- One `grok` process per text save, in a scratch directory, with `--max-turns 1`, `--no-subagents`, `--disable-web-search`, `--no-memory`, `--verbatim`, `--model grok-4.7`, and `--reasoning-effort low`. The text is the prompt file, not an argument. The command does not receive the site's API key.
- The same rule covers a title plus a body, and a single landing field. The schema is the only difference. Grok's `structuredOutput` is the saved text. A bare JSON object is accepted when the envelope is absent.
- A result that blanks a non-empty field, or fills an empty one, is a failed proofread. The status says the version was not saved, and the screen does not reload as if the write might have landed.
- Links (`resource.href` and `*.url`), `portrait`, and `cover` are saved as typed. Empty text skips grok.
- While grok runs, the screen says `proofreading`.
- Tests replace the runner. One test checks that a missing `grok` on `PATH` fails before a process starts.

## Risks / Trade-offs

- [The grok CLI starts slower than the old HTTP call, and a headless run carries the CLI's own prompt.] → The save already waits on the worker, the screen keeps taking keys, and the wait is capped at 90 seconds, the old proof timeout.
- [The browser admin no longer proofreads.] → The operator saves text from r2d2, which is where the check moved.
- [An older r2d2 still calls `POST /api/v1/proof`.] → That route will 404, and that r2d2 already saves the original essay on a 404.
