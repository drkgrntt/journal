import { flushOutbox } from "../utils/outbox.js"

// The Outstanding action items are rendered into the page when it loads (or
// into the service worker's cached copy of it), so a tab left open for hours
// can show items that were done or added elsewhere. When the tab comes back,
// refetch just that block - at most once per TTL, counted from the last fetch,
// not from the last time the tab was visible.
//
// The old list is kept when the fetch fails (offline), and left alone while
// focus is inside it so an edit in progress isn't swapped out from under the
// person.
const TTL_MS = 2 * 60 * 1000
const TIMEOUT_MS = 10000

function initOutstandingRefresh() {
	const box = document.getElementById("outstanding-action-items")
	if (!box || box.dataset.refreshInit) return
	box.dataset.refreshInit = "true"

	let lastFetch = Date.now()
	let inFlight = false

	async function refresh() {
		if (document.visibilityState !== "visible") return
		if (!box.isConnected) {
			document.removeEventListener("visibilitychange", refresh)
			window.removeEventListener("focus", refresh)
			return
		}
		if (inFlight || Date.now() - lastFetch < TTL_MS) return
		if (!navigator.onLine) return
		if (box.contains(document.activeElement)) return

		inFlight = true
		try {
			// Changes made offline must reach the server first, or the refetch
			// would show them as undone.
			await flushOutbox()

			const res = await fetch(box.dataset.refreshUrl, {
				headers: { "HX-Request": "true" },
				credentials: "same-origin",
				signal: AbortSignal.timeout(TIMEOUT_MS),
			})
			// A redirect to login or an error page is not a list.
			if (!res.ok || res.redirected) return
			const html = await res.text()

			lastFetch = Date.now()
			if (box.contains(document.activeElement)) return

			const tpl = document.createElement("template")
			tpl.innerHTML = html
			// Items added since the page loaded are already in the main list.
			// Look only there: the old copy of this block is still in the page.
			const mainList = document.getElementById("action-item-list")
			tpl.content.querySelectorAll("[action-item]").forEach((li) => {
				if (!li.id || !mainList?.querySelector(`[id="${CSS.escape(li.id)}"]`)) return
				// Each item is followed by an out-of-band div that adds its id to the entry form.
				const next = li.nextElementSibling
				if (next?.hasAttribute("hx-swap-oob")) next.remove()
				li.remove()
			})
			if (!tpl.content.querySelector("[action-item]")) tpl.innerHTML = ""

			box.replaceChildren(tpl.content)
			// Wires up the new buttons and fires htmx:load (local date formatting).
			htmx.process(box)
		} catch {
			// Offline or timed out: keep what's on screen, try again next time.
		} finally {
			inFlight = false
		}
	}

	document.addEventListener("visibilitychange", refresh)
	window.addEventListener("focus", refresh)
}

htmx.onLoad(initOutstandingRefresh)
