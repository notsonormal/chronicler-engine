package roommap

import "slices"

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
	cells []point
	on    []bool
}

func newDrawing(rooms int, links []link) *drawing {
	return &drawing{links: links, ways: pairs(links), cells: make([]point, rooms), on: make([]bool, rooms)}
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

// layout gives the visible Rooms their cells. The Rooms of the World go first and the added
// Rooms follow one by one, and hidden Rooms keep their place until the end. So a Room that
// appears never changes the order of the others.
func (d *drawing) layout(fixed, added, visible []int) []point {
	blocks := d.blocks(fixed)
	for len(blocks) > 0 {
		next := max(0, slices.IndexFunc(blocks, d.joinsPlaced))
		d.place(blocks[next])
		blocks = slices.Delete(blocks, next, next+1)
	}
	for _, room := range added {
		d.place(block{rooms: []int{room}, cells: []point{{}}})
	}
	for i := range d.on {
		d.on[i] = slices.Contains(visible, i)
	}
	d.trim(visible)
	return d.cells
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
		shape := &drawing{ways: d.ways, cells: make([]point, len(d.cells)), on: make([]bool, len(d.on))}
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
// another, so far enough out there is an offset whose ways use none of them.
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
				if !joined && !d.apart(b, offset, around) || !d.fits(b, offset) {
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

// apart is true when a block without a way lies outside the other Rooms and beside none.
func (d *drawing) apart(b block, offset point, around box) bool {
	for _, cell := range b.cells {
		cell = cell.plus(offset)
		if around.holds(cell) {
			return false
		}
		for room, on := range d.on {
			if on && abs(d.cells[room].x-cell.x)+abs(d.cells[room].y-cell.y) == 1 {
				return false
			}
		}
	}
	return true
}

// fits is true when the block shares no cell, and no way runs through a Room it does not join.
func (d *drawing) fits(b block, offset point) bool {
	for i, cell := range b.cells {
		for room, on := range d.on {
			if on && d.cells[room] == cell.plus(offset) && room != b.rooms[i] {
				return false
			}
		}
	}
	d.put(b, offset)
	defer d.lift(b)
	return d.countHits(b, through) == 0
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

// trim moves the map to the origin and removes each empty row and column, unless a way
// would then run through a Room.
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
			if d.countHits(all, through) > 0 {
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
