package roommap

import (
	"maps"
	"slices"
)

// link says that a Room lies at a side of another. A side that is not a compass side or a
// stair says only that they join.
type link struct {
	from, to int
	side     string
}

var compass = map[string]point{"north": {0, -1}, "south": {0, 1}, "east": {1, 0}, "west": {-1, 0}}

// stairs have a wanted side on a flat map, not a fixed one.
var stairs = map[string]point{"up": {0, -1}, "down": {0, 1}}

// drawing holds the cell of each Room that has one.
type drawing struct {
	links []link
	ways  [][2]int
	group []int // Rooms that ways connect, directly or not, have the same number
	cells []point
	on    []bool
}

func newDrawing(rooms int, links []link) *drawing {
	ways := pairs(links)
	return &drawing{
		links: links, ways: ways, group: groups(rooms, ways),
		cells: make([]point, rooms), on: make([]bool, rooms),
	}
}

// groups numbers the items so that two of them have the same number when pairs connect them.
func groups(items int, pairs [][2]int) []int {
	group := make([]int, items)
	for i := range group {
		group[i] = i
	}
	for _, p := range pairs {
		from, to := max(group[p[0]], group[p[1]]), min(group[p[0]], group[p[1]])
		for i := range group {
			if group[i] == from {
				group[i] = to
			}
		}
	}
	return group
}

// members lists the items of each group, in the order of their first item.
func members(group []int) [][]int {
	of := map[int][]int{}
	for i, g := range group {
		of[g] = append(of[g], i)
	}
	var out [][]int
	for _, g := range slices.Sorted(maps.Keys(of)) {
		out = append(out, of[g])
	}
	return out
}

// pairs lists each pair of joined Rooms once, in the order of the Rooms.
func pairs(links []link) [][2]int {
	var out [][2]int
	for _, l := range links {
		if p := [2]int{min(l.from, l.to), max(l.from, l.to)}; !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(p, q [2]int) int { return slices.Compare(p[:], q[:]) })
	return out
}

// layout gives the visible Rooms their cells. Each part of the World is drawn on its own. The
// added Rooms follow one by one, and each keeps the parts that it brings together in their
// shape. Hidden Rooms keep their place until the end. So a Room that appears never changes
// the order of the others. The pairs in together are the Rooms that share a map.
func (d *drawing) layout(fixed, added, visible []int, together [][2]int) []point {
	world := slices.DeleteFunc(slices.Clone(together), func(p [2]int) bool {
		return !slices.Contains(fixed, p[0]) || !slices.Contains(fixed, p[1])
	})
	var parts []block
	for _, rooms := range members(groups(len(d.cells), world)) {
		if slices.Contains(fixed, rooms[0]) {
			parts = append(parts, d.assemble(d.blocks(rooms)))
		}
	}
	for _, room := range added {
		apart := func(part block) bool {
			return !slices.ContainsFunc(together, func(p [2]int) bool {
				return p[0] == room && slices.Contains(part.rooms, p[1]) || p[1] == room && slices.Contains(part.rooms, p[0])
			})
		}
		joined := append(slices.DeleteFunc(slices.Clone(parts), apart), block{rooms: []int{room}, cells: []point{{}}})
		parts = append(slices.DeleteFunc(parts, func(part block) bool { return !apart(part) }), d.assemble(joined))
	}
	d.assemble(parts)
	for i := range d.on {
		d.on[i] = slices.Contains(visible, i)
	}
	d.trim(visible)
	return d.cells
}

// assemble places the blocks on an empty map, one after the other, and returns them as one.
func (d *drawing) assemble(blocks []block) block {
	clear(d.on)
	var all block
	for len(blocks) > 0 {
		next := max(0, slices.IndexFunc(blocks, d.joinsPlaced))
		d.place(blocks[next])
		all.rooms = append(all.rooms, blocks[next].rooms...)
		blocks = slices.Delete(blocks, next, next+1)
	}
	for _, room := range all.rooms {
		all.cells = append(all.cells, d.cells[room])
	}
	return all
}

// block is a group of Rooms with a fixed shape.
type block struct {
	rooms []int
	cells []point
}

// blocks follows the compass exits. A Room whose cell is taken, or whose ways would cross
// another Room, starts a block of its own.
func (d *drawing) blocks(rooms []int) []block {
	var out []block
	done := map[int]bool{}
	for _, start := range rooms {
		if done[start] {
			continue
		}
		shape := &drawing{ways: d.ways, group: d.group, cells: make([]point, len(d.cells)), on: make([]bool, len(d.on))}
		b := block{rooms: []int{start}, cells: []point{{}}}
		shape.put(b, point{})
		done[start] = true
		for i := 0; i < len(b.rooms); i++ {
			for _, l := range d.links {
				to, step := l.to, compass[l.side]
				if l.to == b.rooms[i] {
					to, step = l.from, point{-step.x, -step.y}
				} else if l.from != b.rooms[i] {
					continue
				}
				if step == (point{}) || done[to] || !slices.Contains(rooms, to) {
					continue
				}
				one := block{rooms: []int{to}, cells: []point{b.cells[i].plus(step)}}
				if !shape.fits(one, point{}) {
					continue
				}
				shape.put(one, point{})
				done[to] = true
				b.rooms, b.cells = append(b.rooms, to), append(b.cells, one.cells[0])
			}
		}
		out = append(out, b)
	}
	return out
}

func (d *drawing) joinsPlaced(b block) bool {
	return slices.ContainsFunc(d.ways, func(w [2]int) bool {
		return d.on[w[0]] && slices.Contains(b.rooms, w[1]) || d.on[w[1]] && slices.Contains(b.rooms, w[0])
	})
}

func (d *drawing) put(b block, offset point) {
	for i, room := range b.rooms {
		d.cells[room], d.on[room] = b.cells[i].plus(offset), true
	}
}

func (d *drawing) lift(b block) {
	for _, room := range b.rooms {
		d.on[room] = false
	}
}

// place puts a block at the cheapest offset that fits. On equal cost, the top and then the
// right wins. The search ends: only finitely many slopes lead from one Room through
// another, so far enough out there is an offset whose ways use none of them. A block that
// joins no placed Room goes outside the others.
func (d *drawing) place(b block) {
	if !slices.Contains(d.on, true) {
		d.put(b, point{})
		return
	}
	joined := d.joinsPlaced(b)
	around, shape := d.box(), boxOf(b.cells)
	for margin := 1; ; margin++ {
		var best point
		var bestCost []int
		for y := around.min.y - shape.max.y - margin; y <= around.max.y-shape.min.y+margin; y++ {
			for x := around.max.x - shape.min.x + margin; x >= around.min.x-shape.max.x-margin; x-- {
				offset := point{x, y}
				if !joined && b.reaches(around, offset) || !d.fits(b, offset) {
					continue
				}
				if cost := d.cost(b, offset); bestCost == nil || slices.Compare(cost, bestCost) < 0 {
					best, bestCost = offset, cost
				}
			}
		}
		if bestCost != nil {
			d.put(b, best)
			return
		}
	}
}

func (b block) reaches(around box, offset point) bool {
	return slices.ContainsFunc(b.cells, func(cell point) bool { return around.holds(cell.plus(offset)) })
}

// fits is true when the block shares no cell and the map would not mislead.
func (d *drawing) fits(b block, offset point) bool {
	for _, cell := range b.cells {
		for room, on := range d.on {
			if on && d.cells[room] == cell.plus(offset) {
				return false
			}
		}
	}
	d.put(b, offset)
	defer d.lift(b)
	return !d.misleads(b)
}

// misleads is true when a way runs through a Room that it does not join, or when a Room is
// right beside one that no ways lead to, which would look joined.
func (d *drawing) misleads(b block) bool {
	for _, room := range b.rooms {
		for other, on := range d.on {
			if on && d.group[other] != d.group[room] &&
				abs(d.cells[other].x-d.cells[room].x)+abs(d.cells[other].y-d.cells[room].y) == 1 {
				return true
			}
		}
	}
	return d.countHits(b, through) > 0
}

// cost orders the offsets of a block. The first number that differs decides.
func (d *drawing) cost(b block, offset point) []int {
	d.put(b, offset)
	defer d.lift(b)
	wrongSides, wrongStairs, length := 0, 0, 0
	for _, l := range d.links {
		if !d.on[l.from] || !d.on[l.to] || !slices.Contains(b.rooms, l.from) && !slices.Contains(b.rooms, l.to) {
			continue
		}
		dx, dy := d.cells[l.to].x-d.cells[l.from].x, d.cells[l.to].y-d.cells[l.from].y
		length += abs(dx) + abs(dy)
		if side, ok := compass[l.side]; ok && dx*side.x+dy*side.y <= 0 {
			wrongSides++
		}
		if side, ok := stairs[l.side]; ok {
			switch {
			case dx != 0:
				wrongStairs += 2
			case dy*side.y < 0:
				wrongStairs++
			}
		}
	}
	size := d.box()
	// A column is about 1.6 rows wide.
	area := max((size.max.x-size.min.x+1)*16, (size.max.y-size.min.y+1)*10)
	return []int{wrongSides, wrongStairs, d.countHits(b, closeTo), length, area}
}

// countHits counts the Rooms that a way they do not join hits, where the way or the Room is
// in the block. All other pairs stand already.
func (d *drawing) countHits(b block, hits func(cell, a, z point) bool) int {
	count := 0
	for _, w := range d.ways {
		if !d.on[w[0]] || !d.on[w[1]] {
			continue
		}
		check := func(room int) {
			if d.on[room] && room != w[0] && room != w[1] && hits(d.cells[room], d.cells[w[0]], d.cells[w[1]]) {
				count++
			}
		}
		if slices.Contains(b.rooms, w[0]) || slices.Contains(b.rooms, w[1]) {
			for room := range d.on {
				check(room)
			}
			continue
		}
		for _, room := range b.rooms {
			check(room)
		}
	}
	return count
}

// trim moves the map to the origin and removes each empty row and column, unless the map
// would then mislead.
func (d *drawing) trim(visible []int) {
	all := block{rooms: visible}
	around := d.box()
	for _, room := range visible {
		d.cells[room] = point{d.cells[room].x - around.min.x, d.cells[room].y - around.min.y}
	}
	for _, axis := range []point{{1, 0}, {0, 1}} {
		along := func(room int) int { return d.cells[room].x*axis.x + d.cells[room].y*axis.y }
		for line := (around.max.x-around.min.x)*axis.x + (around.max.y-around.min.y)*axis.y; line >= 0; line-- {
			if slices.ContainsFunc(visible, func(room int) bool { return along(room) == line }) {
				continue
			}
			before := slices.Clone(d.cells)
			for _, room := range visible {
				if along(room) > line {
					d.cells[room] = point{d.cells[room].x - axis.x, d.cells[room].y - axis.y}
				}
			}
			if d.misleads(all) {
				d.cells = before
			}
		}
	}
}

func (d *drawing) box() box {
	var cells []point
	for room, on := range d.on {
		if on {
			cells = append(cells, d.cells[room])
		}
	}
	return boxOf(cells)
}
