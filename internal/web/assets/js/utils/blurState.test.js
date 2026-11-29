import test from "node:test"
import assert from "node:assert/strict"
import { REVEAL_IDLE_MS, revealActive } from "./blurState.js"

test("reveal is off without a stored time", () => {
	for (const stamp of [null, undefined, "", "junk", "0"]) {
		assert.equal(revealActive(stamp, 1_000), false)
	}
})

test("reveal lasts until it has been idle too long", () => {
	assert.equal(revealActive("1000", 1000 + REVEAL_IDLE_MS - 1), true)
	assert.equal(revealActive("1000", 1000 + REVEAL_IDLE_MS), false)
})
