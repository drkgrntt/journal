export * from "./dates.js"
import { groupBlurred, parseShown, revealActive } from "./blurState.js"
import { isNewVisit, queueIsStale } from "./pendingVisit.js"

export function setToWindow(key, item) {
	window[key] = item
}

export function hideElement(event, element) {
	if (!event.detail.failed) {
		if (!element) return
		element.classList.add("util-hidden")
	}
}
setToWindow("hideElement", hideElement)

export function showElement(event, element) {
	if (!event.detail.failed) {
		if (!element) return
		element.classList.remove("util-hidden")
	}
}
setToWindow("showElement", showElement)

export function handleHtmxError(event) {
	// Status 0 means the request never reached the server (offline) - there's
	// no response to show, and the journal form reports it in its own status.
	if (event.detail.failed && event.detail.xhr.status !== 0) {
		window.alertDialog(errorMessage(event.detail.xhr))
	}
}

// The text to show for a failed request: the response's message (JSON bodies
// carry it under "message"), plus, for a server error, the random reference
// the server sent so it can be quoted when reporting the problem. Plain-text
// server errors already end with the reference, so it's only added when missing.
function errorMessage(xhr) {
	let message = xhr.response
	try {
		const parsed = JSON.parse(message)
		if (parsed && typeof parsed.message === "string") message = parsed.message
	} catch {}

	const reference = xhr.getResponseHeader("X-Request-ID")
	if (xhr.status >= 500 && reference && !String(message).includes(reference)) {
		message = `${message} (reference: ${reference})`
	}
	return message
}
setToWindow("handleHtmxError", handleHtmxError)

export function handleHtmxSuccess(event, message) {
	if (!event.detail.failed) {
		return window.alertDialog(message)
	}
}
setToWindow("handleHtmxSuccess", handleHtmxSuccess)

export function setUnixValue(dateString, element) {
	if (!element) return
	const date = new Date(dateString)
	element.value = date.getTime()
}
setToWindow("setUnixValue", setUnixValue);

// Weekly is the gentler default for a suggested routine.
const WEEKLY_MS = String(7 * 24 * 60 * 60 * 1000)

export function suggestRoutine(button) {
	const { elements } = button.form
	elements.text.value = button.dataset.suggestion
	elements.frequency.value = WEEKLY_MS
	// Lets the select's own handler hide the custom-hours field.
	elements.frequency.dispatchEvent(new Event("change"))
}
setToWindow("suggestRoutine", suggestRoutine)

// Checking an action item/thankful off, editing one, or adding a new one
// OOB-appends a hidden input into #action-item-ids/#thankful-ids (see
// list.templ's hx-swap-oob) so a journal entry submitted afterward picks it
// up. Both containers start out pre-seeded server-side with whatever this
// entry already has (empty for a brand-new entry) - snapshot that starting
// point on load so a reset can restore exactly it, instead of hardcoding
// "wipe to empty" (which would also erase an existing entry's real,
// already-saved associations).
const PENDING_CONTAINER_IDS = ["action-item-ids", "thankful-ids"]

function snapshotPendingContainers() {
	for (const id of PENDING_CONTAINER_IDS) {
		const container = document.getElementById(id)
		if (!container || container.dataset.pendingSnapshot != null) continue
		container.dataset.pendingSnapshot = container.innerHTML
	}
}
htmx.onLoad(snapshotPendingContainers)

// A visit starts at page load, and again whenever the tab returns after a
// long absence (an installed app resumed from the background hours later).
// Whatever was queued before a visit started was checked off in an earlier
// one.
let visitStart = Date.now()
let hiddenAt = null

function resetPendingContainers() {
	for (const id of PENDING_CONTAINER_IDS) {
		const container = document.getElementById(id)
		if (container) container.innerHTML = container.dataset.pendingSnapshot ?? ""
	}
}

document.addEventListener("visibilitychange", () => {
	if (document.visibilityState === "hidden") {
		hiddenAt = Date.now()
		return
	}
	const now = Date.now()
	const newVisit = isNewVisit(hiddenAt, now)
	hiddenAt = null
	if (!newVisit) return
	visitStart = now
	// Leave the queue alone if an entry is mid-draft: what was checked off
	// while writing it belongs to it.
	if (document.querySelector("[data-draft-started]")) return
	resetPendingContainers()
})

// A brand-new entry's containers start empty, so resetting means discarding
// anything queued before this draft started - but only once the queue has
// actually been sitting a while (this page staying open for a long stretch,
// e.g. items checked off hours earlier). Something checked off seconds
// before typing begins is presumably meant for this entry, so a fresh queue
// is left alone. "A while" is counted from the start of the current visit
// (see visitStart), not from page load, so a page resumed after hours in the
// background doesn't discard what the routine just queued. An existing
// entry's containers start pre-seeded with its real, saved associations - there's no equivalent "session" there, so
// editing it always resets back to that saved set, discarding anything
// queued from interacting with unrelated items elsewhere on the page (e.g.
// the Outstanding sidebar on an old entry you're just reviewing). Only fires
// once per draft (see draftStarted guard) so later keystrokes don't reset
// items checked mid-write.
export function resetPendingActionItemIds(event) {
	const textarea = event.target
	if (textarea.dataset.draftStarted) return
	textarea.dataset.draftStarted = "true"

	const isExistingEntry = textarea.form && textarea.form.dataset.existing === "true"
	if (!isExistingEntry && !queueIsStale(visitStart, Date.now())) return

	resetPendingContainers()
}
setToWindow("resetPendingActionItemIds", resetPendingActionItemIds)

// Toggling the same action item/thankful complete and back queues it again -
// list.templ's OOB append has no memory of what's already queued, so this
// can leave duplicate hidden inputs with the same value. Harmless to the
// save itself (duplicate ids just resolve to the same row), but clean it up
// after every htmx swap so the queue reflects what's actually checked.
function dedupePendingContainers() {
	for (const id of PENDING_CONTAINER_IDS) {
		const container = document.getElementById(id)
		if (!container) continue
		const seen = new Set()
		const inputs = [...container.querySelectorAll("input[type=hidden]")].reverse()
		for (const input of inputs) {
			if (seen.has(input.value)) {
				input.remove()
			} else {
				seen.add(input.value)
			}
		}
	}
}
document.body.addEventListener("htmx:afterSettle", dedupePendingContainers)

;(function() {
	const tz = Intl.DateTimeFormat().resolvedOptions().timeZone
	document.cookie = `tz=${tz}; Path=/; Max-Age=31536000`
})()


export function getCssValue(variable) {
	const style = window.getComputedStyle(document.body)
	return style.getPropertyValue(variable)
}
setToWindow("getCssValue", getCssValue)

// Chart dataset colors are resolved once, when the chart is built, so they
// would stay frozen at whichever theme was active then. This returns the
// resolved colors plus the CSS variables they came from (`themeVars`, ignored
// by Chart.js), so refreshChartTheme can re-resolve them after a theme switch.
export function themedColors(borderVar, backgroundVar) {
	return {
		borderColor: getCssValue(borderVar),
		backgroundColor: getCssValue(backgroundVar),
		themeVars: { borderColor: borderVar, backgroundColor: backgroundVar },
	}
}
setToWindow("themedColors", themedColors)

// Re-colors every chart currently on the page for the now-active theme: the
// Chart.js defaults (axis text/grid, see applyChartDefaults in theme.js) and
// each dataset's own colors.
export function refreshChartTheme() {
	if (!window.Chart) return
	applyChartDefaults()
	for (const chart of Object.values(Chart.instances)) {
		for (const dataset of chart.data.datasets) {
			if (!dataset.themeVars) continue
			for (const [prop, variable] of Object.entries(dataset.themeVars)) {
				dataset[prop] = getCssValue(variable)
			}
		}
		chart.update()
	}
}
document.addEventListener("themechange", refreshChartTheme)

// The user id lives on <main data-user-id> rather than <body id>: login/logout
// swap only the body's *contents* (hx-target="body"), so body attributes go
// stale across those transitions while <main> is always freshly rendered.
export function currentUserId() {
	return document.querySelector("[data-user-id]")?.dataset.userId ?? ""
}

export function shouldBlurText() {
	return localStorage.getItem(`blur-text-${currentUserId()}`) === "true"
}
setToWindow("shouldBlurText", shouldBlurText)

// Paid users can leave some groups unblurred. Like the main setting it's per
// device; <main data-blur-choices> is rendered only with an active plan.
function shownGroupsKey() {
	return `blur-shown-${currentUserId()}`
}

function blursGroup(group) {
	return groupBlurred({
		enabled: shouldBlurText(),
		choices: document.querySelector("[data-blur-choices]") !== null,
		shown: parseShown(localStorage.getItem(shownGroupsKey())),
		group,
	})
}

// The routine chart's labels are routine text.
function shouldBlurLabels() {
	return blursGroup("actions") && !isRevealingAll()
}
setToWindow("shouldBlurLabels", shouldBlurLabels)

// Shared by the dashboard's rating charts (mood-by-topic and the
// month-view mood chart): Math.min(...[]) / Math.max(...[]) evaluate to
// +/-Infinity for an empty values array, which produces an inverted/broken
// y-axis instead of degrading gracefully. Returns null when there's nothing
// to chart so the caller can render an empty state instead of handing
// Chart.js a broken range; otherwise the padded [min, max] range for the
// axis (round=false skips the floor/ceil, for charts - like the month view -
// whose values aren't already whole rating numbers being padded to whole
// ticks).
export function ratingAxisRange(values, { round = true } = {}) {
	if (!values.length) return null
	const lo = Math.min(...values)
	const hi = Math.max(...values)
	return {
		min: (round ? Math.floor(lo) : lo) - 0.3,
		max: (round ? Math.ceil(hi) : hi) + 0.3,
	}
}
setToWindow("ratingAxisRange", ratingAxisRange)

// Paired with ratingAxisRange: swaps a chart container's contents for a
// simple "no data" message instead of building a chart out of an empty
// dataset.
export function renderChartEmptyState(element, message) {
	element.innerHTML = ""
	const p = document.createElement("p")
	p.className = "chart-empty-state"
	p.textContent = message || "No data for this range yet."
	element.appendChild(p)
}
setToWindow("renderChartEmptyState", renderChartEmptyState)

// Builds a { [rating.value]: rating.name } lookup so chart y-axis tick
// labels reflect the actual Rating table instead of a hardcoded 5-point
// scale that can silently drift from it.
export function ratingLabelsByValue(ratings) {
	const labels = {}
	for (const rating of ratings || []) {
		labels[rating.value] = rating.name
	}
	return labels
}
setToWindow("ratingLabelsByValue", ratingLabelsByValue)

// Shared by the dashboard's rating charts (mood-by-topic and the
// month-view mood chart): these all build a single-dataset bar/line Chart.js
// chart out of a `range` (from ratingAxisRange) and `ratingLabels` (from
// ratingLabelsByValue), styled/gridded/legend-less the same way, and mount
// it into a container element the same way (clear it, append a fresh
// canvas). This factors that construction out; callers still own their own
// chart-data mapping (e.g. filtering
// zero/empty values before computing `range`), which Chart.js `type` they
// need, dataset label/colors, and any extra top-level or per-dataset options
// specific to that chart (e.g. `tension`, `spanGaps`).
export function renderRatingChart(element, {
	type,
	labels,
	values,
	range,
	ratingLabels,
	datasetLabel = "Average Rating",
	borderColor,
	backgroundColor,
	borderWidth,
	dataset = {},
	options = {},
} = {}) {
	const canvas = document.createElement("canvas")
	const ctx = canvas.getContext("2d")
	if (!ctx) {
		throw new Error("Canvas not supported")
	}

	const chart = new Chart(ctx, {
		type,
		data: {
			labels,
			datasets: [
				{
					label: datasetLabel,
					data: values,
					borderColor,
					backgroundColor,
					...(borderWidth !== undefined ? { borderWidth } : {}),
					...dataset,
				},
			],
		},
		options: {
			responsive: true,
			maintainAspectRatio: false,
			...options,
			plugins: {
				legend: {
					display: false,
				},
				...(options.plugins || {}),
			},
			scales: {
				x: {
					grid: {
						display: false,
					},
				},
				y: {
					min: range.min,
					max: range.max,
					grid: {
						display: false,
					},
					// beginAtZero: true,
					ticks: {
						callback: function(value) {
							if (value % 1 !== 0) return;
							return ratingLabels[value] ?? value;
						}
					},
				},
				...(options.scales || {}),
			},
		},
	})

	element.innerHTML = "";
	element.appendChild(canvas);

	return chart;
}
setToWindow("renderRatingChart", renderRatingChart)

function isEmptyField(element) {
	if (element.tagName !== "INPUT" && element.tagName !== "TEXTAREA") return false
	return element.value === ""
}

function applyBlur(element) {
	const revealed = element.dataset.revealed === "true"
	const blur = blursGroup(element.getAttribute("blur-group")) && !isRevealingAll() && !isEmptyField(element) && !revealed
	element.style.filter = blur ? "blur(var(--blur-radius, 3px))" : "none"
}

// "Reveal for now" (the eye in the header) unblurs everything without touching
// the saved setting. It lives in sessionStorage so it carries across pages, and
// ends on a second tap, when the tab is hidden, or after sitting idle.
function revealAllKey() {
	return `blur-reveal-${currentUserId()}`
}

function isRevealingAll() {
	return revealActive(sessionStorage.getItem(revealAllKey()), Date.now())
}

// The profile's "Choose what to blur" boxes, shown while blur mode is on.
function refreshBlurChoices() {
	const section = document.getElementById("blur-choices")
	if (!section) return
	section.hidden = !shouldBlurText()
	const shown = parseShown(localStorage.getItem(shownGroupsKey()))
	section.querySelectorAll("input[data-blur-choice]").forEach(box => {
		box.checked = !shown.includes(box.dataset.blurChoice)
	})
}

function refreshBlur() {
	document.querySelectorAll("[can-blur]").forEach(applyBlur)
	refreshBlurChoices()
	const button = document.getElementById("reveal-toggle")
	if (!button) return
	const revealing = isRevealingAll()
	button.hidden = !shouldBlurText()
	button.setAttribute("aria-pressed", String(revealing))
	button.title = revealing ? "Blur text again" : "Reveal text for now"
	button.setAttribute("aria-label", button.title)
}

// Charts hide their labels while blurred, so they redraw too.
function redrawBlur() {
	refreshBlur()
	Object.values(window.Chart?.instances ?? {}).forEach(chart => chart.update())
}

function setRevealingAll(revealing) {
	if (revealing) {
		sessionStorage.setItem(revealAllKey(), String(Date.now()))
	} else {
		sessionStorage.removeItem(revealAllKey())
		// Items tapped open one by one close along with it.
		document.querySelectorAll("[can-reveal]").forEach(el => delete el.dataset.revealed)
	}
	redrawBlur()
}

function toggleRevealAll() {
	setRevealingAll(!isRevealingAll())
}
setToWindow("toggleRevealAll", toggleRevealAll)

for (const type of ["pointerdown", "keydown", "scroll"]) {
	document.addEventListener(type, function() {
		if (isRevealingAll()) sessionStorage.setItem(revealAllKey(), String(Date.now()))
	}, { capture: true, passive: true })
}

setInterval(function() {
	if (sessionStorage.getItem(revealAllKey()) && !isRevealingAll()) setRevealingAll(false)
}, 5000)

// Moving to another page also fires visibilitychange, right after pagehide;
// only hiding the tab or app should end a reveal.
let leavingPage = false
window.addEventListener("pagehide", () => { leavingPage = true })
window.addEventListener("pageshow", () => {
	leavingPage = false
	redrawBlur()
})

htmx.onLoad(refreshBlur)

// The profile's blur checkbox saves itself; this applies it to the page.
document.addEventListener("change", function(e) {
	const group = e.target.dataset.blurChoice
	if (group) {
		const shown = parseShown(localStorage.getItem(shownGroupsKey())).filter(g => g !== group)
		if (!e.target.checked) shown.push(group)
		localStorage.setItem(shownGroupsKey(), JSON.stringify(shown))
	}
	if (group || e.target.id === `blur-text-${currentUserId()}`) redrawBlur()
})

// Elements are blurred by default via CSS to avoid flashing sensitive text
// before the setting above resolves; inputs/textareas additionally reveal
// on focus so they stay editable, then re-blur once focus leaves.
document.addEventListener("focusin", function(e) {
	const element = e.target.closest("[can-blur]")
	if (!element) return
	if (element.tagName !== "INPUT" && element.tagName !== "TEXTAREA") return
	element.style.filter = "none"
})

// [can-reveal] marks text that is meant to be read even with blur on (e.g. the
// daily reminder): a click or Enter/Space toggles it instead of the user having
// to turn the whole setting off.
// A reveal is temporary: it re-blurs after a short while, and whenever the tab
// is hidden, so a revealed entry can't be left open on screen. It lives only
// in the DOM, so navigating or an htmx swap also resets it.
const REVEAL_MS = 15000
const revealTimers = new WeakMap()

function setRevealed(element, revealed) {
	clearTimeout(revealTimers.get(element))
	element.dataset.revealed = revealed ? "true" : "false"
	if (revealed) revealTimers.set(element, setTimeout(() => setRevealed(element, false), REVEAL_MS))
	applyBlur(element)
}

function toggleReveal(element) {
	setRevealed(element, element.dataset.revealed !== "true")
}

document.addEventListener("visibilitychange", function() {
	if (!document.hidden) return
	if (!leavingPage && isRevealingAll()) setRevealingAll(false)
	document.querySelectorAll('[can-reveal][data-revealed="true"]').forEach(el => setRevealed(el, false))
})

document.addEventListener("click", function(e) {
	const element = e.target.closest("[can-reveal]")
	if (element) toggleReveal(element)
})

document.addEventListener("keydown", function(e) {
	if (e.key !== "Enter" && e.key !== " ") return
	const element = e.target.closest("[can-reveal]")
	if (!element) return
	e.preventDefault()
	toggleReveal(element)
})

document.addEventListener("focusout", function(e) {
	const element = e.target.closest("[can-blur]")
	if (!element) return
	if (element.tagName !== "INPUT" && element.tagName !== "TEXTAREA") return
	applyBlur(element)
})
export * from "./confirm.js"
