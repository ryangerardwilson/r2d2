## Context

Saving an essay, a page, or a landing prose field calls the grok CLI, and the work line shows a moving mark until that command ends. A failed proofread does not write the site. Links, photos, the weekly slot, and API keys are already saved as typed. The site has no proof route.

## Goals / Non-Goals

**Goals:**

- Write the operator's title, body, and landing field as they were saved.
- Leave the work line as the plain word `saving`.
- Keep keys live while a save runs.

**Non-Goals:**

- A site change or a deploy.
- Removing the grok CLI from the skills screen.

## Decisions

- `saveEssay`, `savePage`, and `editField` post the values they were given. Their label is `saving`.
- The proofread runner, its errors, and the tick that moves the mark are deleted.
- A site error is still the only answer that means the write did not land. A lost reply still reloads that section.
- The unarchived paint-first change keeps the same save sentence, so a later archive does not put the proofread back.

## Risks / Trade-offs

- [A typo that grok used to correct now stays.] → The operator asked for the typed text.
- [The installed binary still proofreads until install.] → Quit and reopen `r2d2 web` after the next install.
