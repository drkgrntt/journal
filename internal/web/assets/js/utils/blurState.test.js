import test from "node:test"
import assert from "node:assert/strict"
import { REVEAL_IDLE_MS, groupBlurred, parseShown, revealActive } from "./blurState.js"

test("reveal is off without a stored time", () => {
	for (const stamp of [null, undefined, "", "junk", "0"]) {
		assert.equal(revealActive(stamp, 1_000), false)
	}
})

test("reveal lasts until it has been idle too long", () => {
	assert.equal(revealActive("1000", 1000 + REVEAL_IDLE_MS - 1), true)
	assert.equal(revealActive("1000", 1000 + REVEAL_IDLE_MS), false)
})

test("an unreadable choice shows nothing", () => {
	for (const raw of [null, "", "junk", "{}", '"reminders"', "[1]"]) {
		assert.deepEqual(parseShown(raw), [])
	}
	assert.deepEqual(parseShown('["reminders"]'), ["reminders"])
})

test("blur off means nothing is blurred", () => {
	assert.equal(groupBlurred({ enabled: false, choices: true, shown: [], group: "entries" }), false)
})

test("a plan can leave a group unblurred, and only that group", () => {
	const base = { enabled: true, choices: true, shown: ["reminders"] }
	assert.equal(groupBlurred({ ...base, group: "reminders" }), false)
	assert.equal(groupBlurred({ ...base, group: "entries" }), true)
	assert.equal(groupBlurred({ ...base, group: null }), true)
})

test("without a plan the choice is ignored", () => {
	assert.equal(groupBlurred({ enabled: true, choices: false, shown: ["reminders"], group: "reminders" }), true)
})
