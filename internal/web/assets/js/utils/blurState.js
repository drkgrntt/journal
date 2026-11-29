// The pure rules behind blur mode (utils/index.js does the DOM work).

// "Reveal for now" ends after this long without a tap, key or scroll.
export const REVEAL_IDLE_MS = 3 * 60 * 1000

// stamp is the stored time of the last activity while revealing, if any.
export function revealActive(stamp, now) {
	const at = Number(stamp)
	return at > 0 && now - at < REVEAL_IDLE_MS
}

// shown is the stored list of groups the user chose not to blur. It lists the
// exceptions, so anything new or unreadable stays blurred.
export function parseShown(raw) {
	try {
		const list = JSON.parse(raw)
		return Array.isArray(list) ? list.filter((group) => typeof group === "string") : []
	} catch {
		return []
	}
}

// choices is whether the plan allows choosing; without it everything blurs,
// and the stored choice is kept for later.
export function groupBlurred({ enabled, choices, shown, group }) {
	if (!enabled) return false
	return !(choices && group && shown.includes(group))
}
