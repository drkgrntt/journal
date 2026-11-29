// Whether the entry holds nothing of the writer's own yet: it's empty, or still
// exactly the template it was started from (templatePicker.js records that on
// the form).
export function isUnwritten(form, entryEl) {
	if (!entryEl || entryEl.value.trim() === "") return true
	return entryEl.value === form.dataset.templateText
}
