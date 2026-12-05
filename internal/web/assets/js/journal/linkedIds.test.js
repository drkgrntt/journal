import { test } from "node:test"
import assert from "node:assert/strict"
import { linkedIds } from "./linkedIds.js"

const a = "0b8f5a52-1c1e-4d2a-9a57-3f1f0f6f2a11"
const b = "9d2c7e10-5b44-4a0f-8c33-6a2b1e9d4c22"

test("reads one or several IDs", () => {
	assert.deepEqual(linkedIds(`#new=${a}`), [a])
	assert.deepEqual(linkedIds(`#new=${a},${b}`), [a, b])
})

test("ignores other fragments and anything that is not an ID", () => {
	assert.deepEqual(linkedIds(""), [])
	assert.deepEqual(linkedIds("#main-content"), [])
	assert.deepEqual(linkedIds("#new="), [])
	assert.deepEqual(linkedIds(`#new=nope,<script>,${a}`), [a])
})
