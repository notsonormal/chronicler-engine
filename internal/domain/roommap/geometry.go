package roommap

type point struct{ x, y int }

func addPoint(a, b point) point { return point{a.x + b.x, a.y + b.y} }

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func isBetween(p, a, b point) bool {
	if p == a || p == b {
		return false
	}
	cross := (b.x-a.x)*(p.y-a.y) - (b.y-a.y)*(p.x-a.x)
	if cross != 0 {
		return false
	}
	return p.x >= min(a.x, b.x) && p.x <= max(a.x, b.x) &&
		p.y >= min(a.y, b.y) && p.y <= max(a.y, b.y)
}

// clearHard reports whether no way segment passes through the centre of a Room it
// does not join. coords must not already contain shared cells.
func (m mapModel) clearHard(coords map[int]point) bool {
	for _, e := range m.edges {
		a, okA := coords[e.a]
		b, okB := coords[e.b]
		if !okA || !okB {
			continue
		}
		for idx, p := range coords {
			if idx == e.a || idx == e.b {
				continue
			}
			if isBetween(p, a, b) {
				return false
			}
		}
	}
	return true
}

// wayClose reports whether segment a-b crosses the closed box of half-width 0.4
// column and half-height 0.35 row around p. Coordinates are scaled by 100 to keep
// the test exact in integers.
func wayClose(a, b, p point) bool {
	ax, ay := a.x*100, a.y*100
	bx, by := b.x*100, b.y*100
	px, py := p.x*100, p.y*100
	const hw, hh = 40, 35
	corners := [4][2]int{
		{px - hw, py - hh}, {px + hw, py - hh},
		{px + hw, py + hh}, {px - hw, py + hh},
	}
	inside := func(x, y int) bool {
		return x >= px-hw && x <= px+hw && y >= py-hh && y <= py+hh
	}
	if inside(ax, ay) || inside(bx, by) {
		return true
	}
	for i := range 4 {
		c, d := corners[i], corners[(i+1)%4]
		if segmentsCross(ax, ay, bx, by, c[0], c[1], d[0], d[1]) {
			return true
		}
	}
	return false
}

func segmentsCross(ax, ay, bx, by, cx, cy, dx, dy int) bool {
	orient := func(px, py, qx, qy, rx, ry int) int {
		v := (qx-px)*(ry-py) - (qy-py)*(rx-px)
		switch {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	onSeg := func(px, py, qx, qy, rx, ry int) bool {
		return min(px, qx) <= rx && rx <= max(px, qx) &&
			min(py, qy) <= ry && ry <= max(py, qy)
	}
	o1 := orient(ax, ay, bx, by, cx, cy)
	o2 := orient(ax, ay, bx, by, dx, dy)
	o3 := orient(cx, cy, dx, dy, ax, ay)
	o4 := orient(cx, cy, dx, dy, bx, by)
	if o1 != o2 && o3 != o4 {
		return true
	}
	if o1 == 0 && onSeg(ax, ay, bx, by, cx, cy) {
		return true
	}
	if o2 == 0 && onSeg(ax, ay, bx, by, dx, dy) {
		return true
	}
	if o3 == 0 && onSeg(cx, cy, dx, dy, ax, ay) {
		return true
	}
	if o4 == 0 && onSeg(cx, cy, dx, dy, bx, by) {
		return true
	}
	return false
}

func stairsPenalty(dir string, from, to point) int {
	if dir == "up" {
		switch {
		case to.x == from.x && to.y < from.y:
			return 0 // cell above
		case to.x == from.x && to.y > from.y:
			return 1 // cell below
		}
		return 2 // a side, or not on an axis
	}
	if dir == "down" {
		switch {
		case to.x == from.x && to.y > from.y:
			return 0
		case to.x == from.x && to.y < from.y:
			return 1
		}
		return 2
	}
	return 0
}

func wrongCompassSide(dir string, from, to point) bool {
	switch dir {
	case "north":
		return to.y >= from.y
	case "south":
		return to.y <= from.y
	case "east":
		return to.x <= from.x
	case "west":
		return to.x >= from.x
	}
	return false
}

type layoutCost struct {
	wrongCompass int
	wrongStairs  int
	closeWays    int
	wayLength    int
	mapSize      int
}

func (m mapModel) cost(coords map[int]point) layoutCost {
	c := layoutCost{mapSize: mapSizeCost(coords)}
	for _, h := range m.hints {
		from, okF := coords[h.from]
		to, okT := coords[h.to]
		if !okF || !okT {
			continue
		}
		if isCompass(h.dir) {
			if wrongCompassSide(h.dir, from, to) {
				c.wrongCompass++
			}
		} else if isStairs(h.dir) {
			c.wrongStairs += stairsPenalty(h.dir, from, to)
		}
	}
	for _, e := range m.edges {
		a, okA := coords[e.a]
		b, okB := coords[e.b]
		if !okA || !okB {
			continue
		}
		c.wayLength += absInt(b.x-a.x) + absInt(b.y-a.y)
		for idx, p := range coords {
			if idx == e.a || idx == e.b {
				continue
			}
			if wayClose(a, b, p) {
				c.closeWays++
			}
		}
	}
	return c
}

func compareCost(a, b layoutCost) int {
	fields := [...]int{a.wrongCompass - b.wrongCompass, a.wrongStairs - b.wrongStairs, a.closeWays - b.closeWays, a.wayLength - b.wayLength, a.mapSize - b.mapSize}
	for _, d := range fields {
		if d != 0 {
			return d
		}
	}
	return 0
}

func mapSizeCost(coords map[int]point) int {
	if len(coords) == 0 {
		return 0
	}
	minX, maxX, minY, maxY := bounds(coords)
	w, h := maxX-minX+1, maxY-minY+1
	// A column is about 1.6 rows wide.
	return max(w*16, h*10)
}

func bounds(coords map[int]point) (minX, maxX, minY, maxY int) {
	first := true
	for _, p := range coords {
		if first {
			minX, maxX, minY, maxY = p.x, p.x, p.y, p.y
			first = false
			continue
		}
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
	}
	return minX, maxX, minY, maxY
}
