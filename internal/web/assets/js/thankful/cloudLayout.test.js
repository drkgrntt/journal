// Run: node --test internal/web/assets/js/thankful/cloudLayout.test.js
import { test } from "node:test"
import assert from "node:assert/strict"
import { layoutCloud } from "./cloudLayout.js"

// 100 words, biggest first, about the sizes a phone measures.
const boxes = Array.from({ length: 100 }, (_, i) =>
	i < 6 ? { width: 130, height: 56 } : i < 30 ? { width: 90, height: 34 } : { width: 55 + (i % 4) * 12, height: 24 })

const rects = (input, width) => layoutCloud(input, width).positions.map((p, i) => ({ ...p, ...input[i] }))

for (const width of [320, 640]) {
	test(`no two words overlap, and all stay inside ${width}px`, () => {
		const all = rects(boxes, width)
		const { height } = layoutCloud(boxes, width)
		assert.equal(all.length, boxes.length)
		for (const [i, a] of all.entries()) {
			assert.ok(a.x >= 0 && a.x + a.width <= width, `word ${i} sticks out sideways`)
			assert.ok(a.y >= 0 && a.y + a.height <= height + 0.001, `word ${i} sticks out of the height`)
			for (const b of all.slice(i + 1)) {
				assert.ok(!(a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height), `word ${i} overlaps`)
			}
		}
	})
}

test("the first word is in the middle", () => {
	const all = rects(boxes, 640)
	const { height } = layoutCloud(boxes, 640)
	assert.equal(all[0].x + all[0].width / 2, 320)
	assert.ok(Math.abs(all[0].y + all[0].height / 2 - height / 2) < height * 0.2)
})

test("a word wider than the space still gets placed", () => {
	const wide = [{ width: 500, height: 40 }, { width: 400, height: 40 }]
	const { positions } = layoutCloud(wide, 300)
	assert.equal(positions.length, 2)
	assert.ok(Math.abs(positions[0].y - positions[1].y) >= 40)
})

test("no words", () => {
	assert.deepEqual(layoutCloud([], 300), { positions: [], height: 0 })
})
