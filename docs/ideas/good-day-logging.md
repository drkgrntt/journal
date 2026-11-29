# Ideas: keeping good days visible

Status: ideas only. Written 2026-11-26, trimmed 2026-11-28. Nothing here was run or tested on a device. Shipped since: standalone thankfuls in export, thankfuls above actions, and the two suggested routines (so descriptions of the old layout below are history). The reflection view is built as a word cloud at `/thankfuls` (see `CLAUDE.md`); word stems and a hide button may come later.

**Problem:** bad days get written about more than good days, so the record leans negative.

**Constraints:** privacy first, no streaks, no guilt, no AI reading entries.

## Conversation, 2026-11-26

This section is where things stand. Code notes follow it.

### The problem

- Bad days get written about more than good days, so the record gives a bleaker picture than the life actually lived.
- Noticing good days is maintenance, like stretching. It won't stop a car accident or bad eating, but it keeps the mindset (and body) in the right place.
- A gap in journaling can mean things were mostly fine, so what gets written afterwards can skew negative. Not noticing the good is not necessarily why things go badly.
- Thankfuls exist for this, but they are easy to forget in the moment.
- Writing still matters. Getting thoughts out is a tangible way of acknowledging them, even if they are never read again.
- This is for anyone using the journal.

### Ideas explored

**A routine as the cue.** During a good stretch you aren't opening the app, so a better prompt inside it goes unseen. A routine with "email me" on is a cue you chose, and it waits if ignored. You can try this today with no changes. The routine email links to `/dashboard` (`internal/controllers/recurringActionItem.controller.go`), where the Today tab has the thankful box (`EntryBody` in `internal/web/journal/new.templ`). Writing there and ticking the item on the same screen is a small enough flow.

**Two suggested routines.** A thankful and a positive free write have different purposes: one names something good, the other stays with it for a while. They can go together but are separate. Draft wording:

- "Write down something you're thankful for"
- "Write about something good lately"

Tapping a suggestion would prefill the routine form (`internal/web/recurringActionItems/form.templ`). Nothing is created for anyone automatically. A weekly default seems gentler than daily.

**Move thankfuls above actions.** Today the whole action column, including every outstanding item, comes before thankfuls, so a long list pushes them out of view (desktop bottom right, off screen on mobile). `EntryBody` is shared by the new-entry page and the Today tab, so one change covers both. The journal form stays first. On mobile, thankfuls would likely still be below it, just much closer. Not checked in a rendered page.

**Reflecting on thankfuls.** A word cloud is the direction, not a requirement. What it should do:

- Big words (for example, the people someone loves) bring warmth at a glance.
- Small, rare words remind you of things you were once glad about and why.

Shapes considered:

| Shape | Good at | Weak at |
| --- | --- | --- |
| Word cloud, tap a word to see its whole lines | What recurs, plus the context behind it | Small words may be filler |
| Jar: a few whole thankfuls pulled at random, draw again | Rediscovery in your own sentences, works with only a handful | Shows recurrence only by chance |
| Dense, plain page of all lines by month | Noticing repeats yourself, no counting | No warmth at a glance, a bit generic |
| Ordinary list page (`ListPage` in `thankful/list.templ`, not routed) | Ownership: you can always get to them | Not a way of reflecting |

### Where we landed

- Move thankfuls above actions.
- Offer the two suggested routines.
- A reflection view for thankfuls, with the word cloud as the leading candidate: size shows what keeps coming up, tapping a word shows a few of its lines. If real data makes the cloud mush, the jar works on its own.
- Thankful placement and reflection are free. Routines (the reminder) stay paid.
- That is also a sensible order. The cloud comes last, once there are thankfuls to put in it.

### What we set aside

- **Counts or rankings in the cloud** ("walk, 14"): that is the app interpreting you.
- **Merging the two prompts into one routine:** they do different jobs.
- **Checking off a routine without writing:** putting it into words is the point.
- **Entry templates as the cue:** they fill the journal text box, not the thankful box, are paid, and are only seen once you are already there.
- **Reflection over journal entries:** entries are a mixed bag. This is thankfuls only.
- **Web push and the tap-only check-in:** a cheaper input doesn't help someone who isn't thinking about it. Not ruled out for good.

### Tensions and tradeoffs

- The app's stance is that nothing analyzes or resurfaces what you write. A cloud counts words. The case for it: thankfuls only, your own words, on your own server, no AI, no conclusions, only when you go there, never emailed or pushed. That line should be drawn on purpose and said plainly in the product copy, so it doesn't spread to entries.
- The app is for being honest without feeling stupid about it. Having a list or view doesn't mean it's meant to be read, only that it can be. Knowing words are counted could still change how people write them.
- Noticing is valuable even if never reread. Reflection is a second, separate good, and shouldn't become the reason to write.
- A routine creates an action item, so you write in one place and tick it off in another.
- The practice shouldn't be asked to prevent bad stretches, or the next one feels like failing at maintenance.

### Open questions

- Will a routine actually work as the cue? Try one for a month.
- Do the small words mean anything on real data, or is it filler? How are common words and possessive forms of the same name handled?
- Where does the reflection view live: a page of its own, or a pattern on the Patterns tab (which people can hide)?
- Counting words means decrypting all of a user's thankfuls for each view. No pattern reads text today.
- Should the free thankful view be reachable for people who never use routines? (Assumed yes.)
- Which product copy changes: about page, blog entry, privacy policy?

### Rough size

| Piece | Size |
| --- | --- |
| Move thankfuls above actions | Small |
| Suggested routines | Small |
| Thankful reflection view | Medium |

---

## Code notes

For ideas that are not in "Where we landed". They are not planned.

### Charting by day instead of by entry

Stops one hard day counting several times. It can't add good days that were never logged.

- Already by day: calendar, year in pixels, rating flow, both comparison charts.
- Still per entry: how you tend to feel, rating by topic, week by time of day, what you're writing about.
- Rating flow draws over empty days (`spanGaps: true` in `moodChart.js`).
- No data model change. Pure logic goes in `internal/patterns/`.
- If built: use the mean for a day, rounded half up as `bucketDaysByRating` does.

### A cheap check-in

- A check-in can be an ordinary `Journal` with a rating and little or no text. Rating-only entries already save, including offline.
- Entry templates are the wrong fit: text only, paid, unavailable offline.
- If built: a small separate view posting to `POST /api/journal` with a `draftId`, added to `sw.js` (`warm`, `SHELL_PATHS`). Chips as entry text, never `Journal.Metadata` (plaintext).
- `RequireAuth` redirects a signed-out visitor to login without remembering where they were going.

### Thankfuls

- A thankful added before an entry is saved gets attached to it; otherwise it stays standalone.
- Standalone thankfuls show only as a count in the calendar lens. `ListPage` in `thankful/list.templ` has no route.
- The outbox doesn't send when a thankful was written, so an offline one is dated when it syncs.

### Web push, if wanted later

| | Android (Chrome / installed PWA) | iOS / iPadOS |
| --- | --- | --- |
| Web push | Yes | 16.4+, only for sites added to the Home Screen |
| Permission | User prompt | User prompt, after a tap, in the Home Screen app |
| Action buttons on the notification | Yes | Not supported (caniuse, through 27.2) |
| Type a reply in the notification | Don't count on it (unconfirmed) | No action support to build on |
| Tap opens a chosen page | Yes (standard behavior) | Expected, test on a device |
| Inside our Capacitor shell | Android WebView has no Push API | Would likely need native push too (unconfirmed) |

- **Design for tapping the notification to open the check-in.** Action buttons ("Good", "Great") would be an Android-only extra. The number shown is limited (commonly two, not confirmed here), so five ratings won't fit.
- **Logging straight from a button** means the service worker writes with your session cookie, and needs its own offline and expired-session handling.
- **Needs:** a subscriptions table (migration), VAPID keys, a `push` and `notificationclick` handler in `sw.js`, a sender job beside `jobs/reminderEmail.job.go`, and likely a new Go dependency.
- **Privacy:** notifications go through Google's or Apple's push service. Payloads are encrypted in transit by the protocol, but keep them generic anyway, with no user text. Subscription endpoints are device identifiers and the privacy policy (`landings/privacy.templ`) would need updating.
- **Native push** would add a third party SDK (such as FCM) to the shell. That is a bigger privacy decision.

Sources: [caniuse: notification actions](https://caniuse.com/mdn-api_notification_actions), [MDN: showNotification](https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerRegistration/showNotification), [iOS web push requirements](https://progressivewebapps.com/background/ios-web-push/), [Android WebView push](https://code2native.com/blog/webview-push-notifications-android). The last two are third party write-ups. Verify on real devices before building.
