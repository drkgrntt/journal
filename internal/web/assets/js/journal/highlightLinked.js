import { linkedIds } from "./linkedIds.js"

// A routine email links here naming the items it was about. They are marked,
// not unblurred. One that has since been completed or deleted isn't listed, so
// nothing happens for it.
const found = linkedIds(location.hash)
	.map(id => document.getElementById(`action-item-${id}`))
	.filter(Boolean)

found.forEach(item => item.classList.add("linked"))
found[0]?.scrollIntoView({ block: "center" })
