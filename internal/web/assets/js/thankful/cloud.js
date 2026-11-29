// Turns the wrapped list of words into a cloud. Without this script the words
// stay a plain centred list.
import { layoutCloud } from "./cloudLayout.js"

const cloud = document.querySelector(".word-cloud")

function arrange() {
	cloud.classList.add("laid-out")
	const items = [...cloud.children]
	const size = (li) => Number(li.dataset.size)
	// Biggest first, so they take the middle. The sort is stable and the DOM
	// order (alphabetical, for the keyboard) is left alone.
	const bySize = [...items].sort((a, b) => size(b) - size(a))
	const boxes = bySize.map((li) => ({ width: li.offsetWidth, height: li.offsetHeight }))
	const width = cloud.clientWidth
	// A narrow screen gets a taller cloud.
	const { positions, height } = layoutCloud(boxes, width, width < 480 ? 1.2 : 0.65)
	bySize.forEach((li, i) => {
		li.style.left = `${positions[i].x}px`
		li.style.top = `${positions[i].y}px`
	})
	cloud.style.height = `${height}px`
}

if (cloud) {
	arrange()
	// Web fonts change the words' sizes once they arrive.
	document.fonts.ready.then(arrange)
	let lastWidth = cloud.clientWidth
	new ResizeObserver(() => {
		if (cloud.clientWidth === lastWidth) return
		lastWidth = cloud.clientWidth
		arrange()
	}).observe(cloud)
}
