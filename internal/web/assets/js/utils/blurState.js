// The pure rules behind blur mode (utils/index.js does the DOM work).

// "Reveal for now" ends after this long without a tap, key or scroll.
export const REVEAL_IDLE_MS = 3 * 60 * 1000

// stamp is the stored time of the last activity while revealing, if any.
export function revealActive(stamp, now) {
	const at = Number(stamp)
	return at > 0 && now - at < REVEAL_IDLE_MS
}
