const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/

// The action item IDs named by a "#new=<id>,<id>" fragment.
export function linkedIds(hash) {
	if (!hash.startsWith("#new=")) return []
	return hash.slice("#new=".length).split(",").filter(id => UUID.test(id))
}
