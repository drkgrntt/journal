// Run: node --test internal/web/assets/js/journal/textToSpeech.test.js
//
// Dictation sets the textarea's value from a speech result. The journal form
// autosaves on "input", which a script setting .value never fires, so the
// dictated text has to announce itself.
import { test } from "node:test"
import assert from "node:assert/strict"

// utils/index.js starts an interval at load that reads sessionStorage.
globalThis.setInterval = () => 0
globalThis.sessionStorage = { getItem: () => null, setItem: () => {}, removeItem: () => {} }
globalThis.localStorage = globalThis.sessionStorage
globalThis.window = new EventTarget()
let input = null
globalThis.document = Object.assign(new EventTarget(), {
	body: new EventTarget(),
	visibilityState: "visible",
	querySelector: () => input,
	querySelectorAll: () => [],
	getElementById: () => null,
})
globalThis.htmx = { onLoad: () => {} }

let recognition = null
window.SpeechRecognition = class {
	start() {}
	stop() {}
	constructor() {
		recognition = this
	}
}

const { textToSpeech } = await import("./textToSpeech.js")

class FakeInput extends EventTarget {
	constructor(value = "") {
		super()
		this.value = value
	}
}

function dictate(transcript, { final = true } = {}) {
	recognition.onresult({ resultIndex: 0, results: [Object.assign([{ transcript }], { isFinal: final })] })
}

function start(value = "") {
	input = new FakeInput(value)
	textToSpeech({ innerHTML: "" }, "#entry")
	const events = []
	input.addEventListener("input", (e) => events.push(e))
	return events
}

test("dictated text is added to the entry", () => {
	start("Today")
	dictate("was fine")
	assert.equal(input.value, "Today was fine")
})

test("dictated text fires an input event so autosave sees it", () => {
	const events = start()
	dictate("hello")
	assert.equal(events.length, 1)
	assert.equal(events[0].bubbles, true)
})

test("a partial result changes nothing and fires nothing", () => {
	const events = start("Today")
	dictate("was fi", { final: false })
	assert.equal(input.value, "Today")
	assert.equal(events.length, 0)
})
