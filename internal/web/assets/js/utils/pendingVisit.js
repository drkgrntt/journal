// Pure rules for deciding when the entry form's pending action item/thankful
// queue is old enough to discard. Kept free of the DOM so `node --test` can run it.

export const STALE_QUEUE_THRESHOLD_MS = 30 * 60 * 1000

// A tab hidden this long (an installed app left in the background) counts as
// a new visit when it comes back.
export const LONG_ABSENCE_MS = 30 * 60 * 1000

// True when a tab that went hidden at hiddenAt is returning at now after
// long enough to be a new visit. A null hiddenAt (never hidden) is not one.
export function isNewVisit(hiddenAt, now, threshold = LONG_ABSENCE_MS) {
	return hiddenAt != null && now - hiddenAt >= threshold
}

// True when the current visit started long enough ago that anything queued
// before typing began was probably checked off in an earlier visit.
export function queueIsStale(visitStart, now, threshold = STALE_QUEUE_THRESHOLD_MS) {
	return now - visitStart >= threshold
}
