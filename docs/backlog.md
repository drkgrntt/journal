# Backlog

Every open item, one line each. Not yet prioritized. Details live in the linked file. Remove a line when it ships.

Last gathered 2026-11-28.

## Data safety and privacy

| Item | Size | Source |
|---|---|---|
| Restore never tried with a real R2 backup | About an hour | [backup restore](backup-restore.md) |
| `journal/autosave.test.js` hangs under `node --test` | Small | found 2026-12-05 |
| Dictated text isn't autosaved or drafted until something else changes: `journal/textToSpeech.js` sets the value without firing `input` | Small | found 2026-11-28 |

## Unverified

| Item | Source |
|---|---|
| Backup failure alert and email job purge: deployed. Check old jobs are gone; no real failure alert has been seen | [backup restore](backup-restore.md) |
| Stripe cancel on account deletion never tried in test mode | [data deletion](archive/data-deletion-fix.md) |
| Monthly/annual switching in the Stripe portal | [subscription](subscription-plan.md) |
| Post-deploy security checks (CSP console errors, login/reset, rate limit) were ticked before the deploy | [security audit](archive/security-audit-findings.md) |
| Native app on a real device: session, offline sync, safe areas, keyboard | [mobile](../mobile/README.md) |

## Product

| Item | Size | Source |
|---|---|---|
| Try a routine as the good-day cue for a month (no code) | None | [good days](ideas/good-day-logging.md) |
| Thankful words: check on real data that small words aren't filler | A look | [good days](ideas/good-day-logging.md) |
| Rewrite landing page and blog copy | Writing | [site copy](ideas/site-copy.md) |
| `make usage` count, plus a privacy page sentence | Small | [usage count](ideas/usage-count.md) |

## UI

Rating wrap, tablet and desktop layout were seen 2026-11-25 and not rechecked since.

| Item | Source |
|---|---|
| Rating buttons wrap awkwardly | [UI audit](ui-audit-findings.md) |
| Today / New Entry is cramped on tablet | [UI audit](ui-audit-findings.md) |
| Desktop Today is lopsided with a long action list | [UI audit](ui-audit-findings.md) |
| Confirm icon-only buttons have labels | [UI audit](ui-audit-findings.md) |
| Uneven line gaps in the entry templates list | [UI audit](ui-audit-findings.md) |

## Cleanup

| Item | Source |
|---|---|
| Some chart handlers load and decrypt entry text they don't use (such as `getMoodChart`) | [good days](ideas/good-day-logging.md), [calendar fix](archive/calendar-data-fix.md) |
| Rating flow's default view ends at the start of today, so today is missing | found 2026-11-26 |

## Before an app store release

All from [mobile](../mobile/README.md): icons and splash, store billing rules, mention the app in the privacy policy, consider biometric lock.

## Parked

Not planned. Listed so they aren't rediscovered.

- Thankful words: merge word stems, hide a word: [good days](ideas/good-day-logging.md)
- Check-in view, charting by day, web push: [good days](ideas/good-day-logging.md)
- Commonplace book app: [site copy](ideas/site-copy.md)
- Offline follow-ups (unique index on `clientId`, refresh cached page after sync): [offline](offline-plan.md)
- Text size setting (free or paid): [subscription](subscription-plan.md)
- Topics over time and other patterns: [patterns](archive/patterns-dashboard-findings.md)
- Detaching an item from an entry: [journal actions](archive/journal-actions-findings.md)
- Strict script CSP: [security audit](archive/security-audit-findings.md)
