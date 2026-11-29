// "Start from a template" on the new-entry form. The server renders only an
// empty, hidden picker for subscribers; the templates themselves are fetched
// here at runtime, so the service worker's cached /journal/new page never holds
// template text. Offline or on any error the picker simply stays hidden.
//
// A picked template is only a starting point: nothing is saved until the text
// differs from it (see unwritten.js), so templates can be looked through freely.

import { isUnwritten } from "./unwritten.js"

function initTemplatePicker() {
	const picker = document.getElementById("template-picker")
	if (!picker || picker.dataset.templatePickerInit) return
	picker.dataset.templatePickerInit = "true"

	const select = picker.querySelector("select")
	const entryEl = document.getElementById("entry")
	const form = entryEl?.form
	if (!select || !form) return

	let templates = []
	// The option matching what the textarea was last filled from.
	let selected = ""

	fetch("/api/entry-templates", { headers: { Accept: "application/json" }, credentials: "same-origin" })
		.then((response) => (response.ok ? response.json() : []))
		.then((items) => {
			if (!Array.isArray(items) || items.length === 0) return
			templates = items
			for (const item of items) {
				const option = document.createElement("option")
				option.value = item.id
				option.textContent = item.name
				select.appendChild(option)
			}
			picker.hidden = false
		})
		.catch(() => {})

	select.addEventListener("change", async () => {
		const template = templates.find((item) => item.id === select.value)
		const untouched = isUnwritten(form, entryEl)

		// "None" takes an untouched, unsaved template back out, and otherwise
		// leaves the text alone.
		if (!template) {
			selected = ""
			if (untouched && form.hasAttribute("hx-post")) fill("")
			return
		}

		if (!untouched && !(await window.confirmDialog("Replace what you've written with this template?", "Replace"))) {
			select.value = selected
			return
		}

		selected = template.id
		fill(template.body)
		entryEl.focus()
		entryEl.setSelectionRange(entryEl.value.length, entryEl.value.length)
	})

	function fill(text) {
		entryEl.value = text
		// Read back from the textarea, which normalizes line endings. Recorded
		// before the input event so autosave already sees it as untouched.
		form.dataset.templateText = entryEl.value
		// The normal input event, so autosave reacts as it would to typing.
		entryEl.dispatchEvent(new Event("input", { bubbles: true }))
	}
}

htmx.onLoad(initTemplatePicker)
