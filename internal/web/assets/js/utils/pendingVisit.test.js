// Run: node --test internal/web/assets/js/utils/pendingVisit.test.js
import { test } from "node:test"
import assert from "node:assert/strict"
import { isNewVisit, queueIsStale, LONG_ABSENCE_MS, STALE_QUEUE_THRESHOLD_MS } from "./pendingVisit.js"

test("a tab hidden for hours is a new visit on return", () => {
	assert.equal(isNewVisit(1000, 1000 + 3 * 60 * 60 * 1000), true)
})

test("a brief switch away is not a new visit", () => {
	assert.equal(isNewVisit(1000, 1000 + 10 * 1000), false)
})

test("exactly the absence threshold counts as a new visit", () => {
	assert.equal(isNewVisit(0, LONG_ABSENCE_MS), true)
	assert.equal(isNewVisit(0, LONG_ABSENCE_MS - 1), false)
})

test("a tab that was never hidden is not a new visit", () => {
	assert.equal(isNewVisit(null, 99999999999), false)
})

test("a fresh visit's queue is not stale, even if the page loaded hours ago", () => {
	const loadedAt = 0
	const returnedAt = 5 * 60 * 60 * 1000
	assert.equal(queueIsStale(loadedAt, returnedAt + 60 * 1000), true)
	assert.equal(queueIsStale(returnedAt, returnedAt + 60 * 1000), false)
})

test("a visit that runs past the threshold goes stale", () => {
	assert.equal(queueIsStale(0, STALE_QUEUE_THRESHOLD_MS), true)
	assert.equal(queueIsStale(0, STALE_QUEUE_THRESHOLD_MS - 1), false)
})
