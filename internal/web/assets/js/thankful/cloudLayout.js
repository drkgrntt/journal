// Places boxes outwards from the middle along a spiral, so the first ones
// (pass them biggest first) sit at the centre and the rest pack around them.
// Pure: no DOM.

const STEP = 0.15
const SPREAD = 2.5

const overlaps = (a, b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height

// boxes: [{width, height}]. Returns {positions: [{x, y}], height}, with x from
// the left of a space `width` wide and y from the top of the result. `squash`
// is the cloud's rough height relative to its width.
export function layoutCloud(boxes, width, squash = 0.65) {
	const placed = []
	for (const box of boxes) {
		for (let t = 0; ; t += STEP) {
			const candidate = {
				// A box as wide as the space can only be centred.
				x: (box.width >= width ? 0 : SPREAD * t * Math.cos(t)) - box.width / 2 + width / 2,
				y: SPREAD * t * Math.sin(t) * squash - box.height / 2,
				width: box.width,
				height: box.height,
			}
			const inside = box.width >= width || (candidate.x >= 0 && candidate.x + box.width <= width)
			if (inside && !placed.some((other) => overlaps(candidate, other))) {
				placed.push(candidate)
				break
			}
		}
	}
	if (placed.length === 0) return { positions: [], height: 0 }
	const top = Math.min(...placed.map((p) => p.y))
	const bottom = Math.max(...placed.map((p) => p.y + p.height))
	return { positions: placed.map((p) => ({ x: p.x, y: p.y - top })), height: bottom - top }
}
