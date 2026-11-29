# Blur mode and reveal

Blur mode (profile setting, stored per device in `localStorage` as `blur-text-<userId>`) blurs sensitive text so no one can read over your shoulder. This note covers how you read blurred text on purpose, and an idea we deferred.

## What shipped

Tap-to-reveal. Any read-only blurred text marked `can-blur can-reveal tabindex="0"` unblurs on click or Enter/Space, and blurs again on the next tap.

- Applies to journal entries (list and view), action items, routines, thankfuls, reminders, and entry templates.
- A reveal is temporary: it re-blurs after 15 seconds (`REVEAL_MS`) and whenever the tab is hidden (`visibilitychange`). It lives only in the DOM, so navigation or an htmx swap resets it too.
- Form inputs and textareas are unchanged: they unblur on focus and re-blur on focusout.
- Logic is in `internal/web/assets/js/utils/index.js` (`setRevealed`, `toggleReveal`); the pointer cursor on blurred, tappable text is in `assets/css/utils/utils.css`.
- The journal list's entry text sits outside the card's link, so a tap reveals without opening the entry.
- New read-only blurred text should get `can-reveal tabindex="0"` too, or it can only be read by turning blur off.

## Reveal for now (free)

An eye button in the header, shown to signed-in users while blur mode is on, unblurs everything.

- Held in `sessionStorage` (`blur-reveal-<userId>`), so it carries across pages and never changes the saved settings.
- Ends on a second tap, when the tab or app is hidden, or after 3 idle minutes (`REVEAL_IDLE_MS`). Logout clears it.
- Page navigation also fires `visibilitychange`, so a `pagehide` flag keeps that from ending it.
- It took the header spot of the light/dark button. Signed-in users set light/dark on the profile's Appearance card (free); signed-out visitors keep the header button.

## Choosing what to blur (paid)

Under the profile's blur checkbox: entries and templates, actions and routines, thankfuls, reminders. All blurred by default.

- Saved per device as the list of groups *not* blurred (`blur-shown-<userId>`), so anything new stays blurred.
- Applies only when `<main>` has `data-blur-choices` (active plan, grace included). A lapsed plan blurs everything and keeps the choice.
- Every `can-blur` element needs `blur-group="..."`; `web/profile/blur_test.go` fails without one. Pure rules are in `utils/blurState.js`.

## Ideas considered and rejected

- **Long-press:** collides with text selection and the context menu on mobile, and isn't discoverable.
- **Highlight to reveal:** no reliable hook; a selection can't be detected before text is selected, and it's awkward on touch.
- **Hover:** doesn't exist on phones and makes accidental reveals easy on desktop.

## Copy

The landing page, about page, and the "what is Contour Journal" blog post mention blur mode in general terms ("a blur mode if you're somewhere public"). They don't describe how reading works, so they didn't need to change. The blog sentence could take a clause like "and a tap on any blurred text shows it for a few seconds" if that's ever wanted.

## Gotcha: elements built in JS

`[can-blur]` is blurred by CSS by default, and `utils/index.js` clears it per element on htmx's load event. An element created with `createElement` never gets that pass, so it stays blurred even with blur mode off. After inserting one, call `htmx.trigger(el, "htmx:load")` (see `addPending` in `js/journal/offlineItems.js`).
