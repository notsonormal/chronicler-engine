package roommap

import "sort"

type block struct {
	nodes []int
	pos   map[int]point
}

type pendingBlockEntry struct {
	from int
	to   int
	dir  string
}

// blocks splits the local Rooms into fixed shapes joined by compass exits. A Room
// that would take a used cell or put a way through a Room starts a later block.
func (m mapModel) blocks(local []int) []block {
	localSet := make(map[int]bool, len(local))
	for _, idx := range local {
		localSet[idx] = true
	}
	assigned := make(map[int]bool, len(local))
	var out []block
	for _, start := range local {
		if assigned[start] {
			continue
		}
		b := m.buildBlock(start, localSet)
		for _, idx := range b.nodes {
			assigned[idx] = true
		}
		out = append(out, b)
	}
	return out
}

func (m mapModel) buildBlock(start int, localSet map[int]bool) block {
	coords := map[int]point{start: {0, 0}}
	occupied := map[point]int{{0, 0}: start}
	rejected := map[int]bool{}
	queue := []int{start}
	var pending []pendingBlockEntry
	pendingAt := 0
	tryAdd := func(from int, to int, dir string) bool {
		if !localSet[to] || to == from {
			return false
		}
		if _, placed := coords[to]; placed || rejected[to] {
			return false
		}
		p := addPoint(coords[from], deltaFor(dir))
		if _, used := occupied[p]; used {
			rejected[to] = true
			return false
		}
		coords[to] = p
		if !m.clearHard(coords) {
			delete(coords, to)
			rejected[to] = true
			return false
		}
		occupied[p] = to
		queue = append(queue, to)
		return true
	}
	for {
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, e := range m.compAdj[u] {
				if !localSet[e.to] {
					continue
				}
				if _, placed := coords[e.to]; placed || rejected[e.to] {
					continue
				}
				if e.agreed {
					tryAdd(u, e.to, e.dir)
				} else {
					pending = append(pending, pendingBlockEntry{from: u, to: e.to, dir: e.dir})
				}
			}
		}
		placed := false
		for pendingAt < len(pending) {
			pe := pending[pendingAt]
			pendingAt++
			if _, ok := coords[pe.to]; ok || rejected[pe.to] {
				continue
			}
			if tryAdd(pe.from, pe.to, pe.dir) {
				placed = true
				break
			}
		}
		if !placed && len(queue) == 0 {
			break
		}
	}
	minX, _, minY, _ := bounds(coords)
	nodes := make([]int, 0, len(coords))
	normalized := make(map[int]point, len(coords))
	for idx, p := range coords {
		nodes = append(nodes, idx)
		normalized[idx] = point{p.x - minX, p.y - minY}
	}
	sort.Ints(nodes)
	return block{nodes: nodes, pos: normalized}
}

// layoutArea places all Rooms of one area, hidden ones included, then drops hidden
// Rooms and removes an empty row or column when the hard rule still holds after it.
func (m mapModel) layoutArea(local []int, visible []bool) map[int]point {
	bs := m.blocks(local)
	if len(bs) == 0 {
		return map[int]point{}
	}
	placed := make(map[int]point, len(local))
	placedBlocks := make([]bool, len(bs))
	for _, idx := range bs[0].nodes {
		placed[idx] = bs[0].pos[idx]
	}
	placedBlocks[0] = true
	remaining := len(bs) - 1
	for remaining > 0 {
		bi, hasWay := -1, false
		for i, b := range bs {
			if !placedBlocks[i] && m.blockHasWayToPlaced(b, placed) {
				bi, hasWay = i, true
				break
			}
		}
		if bi < 0 {
			for i := range bs {
				if !placedBlocks[i] {
					bi = i
					break
				}
			}
		}
		b := bs[bi]
		off := m.placeBlock(b, placed, hasWay)
		for _, idx := range b.nodes {
			placed[idx] = addPoint(b.pos[idx], off)
		}
		placedBlocks[bi] = true
		remaining--
	}

	visCoords := make(map[int]point, len(local))
	for _, idx := range local {
		if visible[idx] {
			visCoords[idx] = placed[idx]
		}
	}
	if len(visCoords) == 0 {
		return visCoords
	}
	minX, _, minY, _ := bounds(visCoords)
	for idx, p := range visCoords {
		visCoords[idx] = point{p.x - minX, p.y - minY}
	}
	return m.trim(visCoords)
}

func (m mapModel) blockHasWayToPlaced(b block, placed map[int]point) bool {
	inBlock := make(map[int]bool, len(b.nodes))
	for _, idx := range b.nodes {
		inBlock[idx] = true
	}
	for _, e := range m.edges {
		aIn, bIn := inBlock[e.a], inBlock[e.b]
		if aIn == bIn {
			continue
		}
		if aIn {
			if _, ok := placed[e.b]; ok {
				return true
			}
		} else if _, ok := placed[e.a]; ok {
			return true
		}
	}
	return false
}

func combinedCoords(placed map[int]point, b block, off point) map[int]point {
	out := make(map[int]point, len(placed)+len(b.nodes))
	for idx, p := range placed {
		out[idx] = p
	}
	for _, idx := range b.nodes {
		out[idx] = addPoint(b.pos[idx], off)
	}
	return out
}

type placement struct {
	offset point
	cost   layoutCost
	minX   int
	maxX   int
	minY   int
}

func (m mapModel) placeBlock(b block, placed map[int]point, hasWay bool) point {
	_, blockMaxX, _, blockMaxY := bounds(b.pos)
	minPX, maxPX, minPY, maxPY := bounds(placed)
	// This loop ends: with a larger margin an offset far enough along a fresh
	// slope keeps every cross way clear of other Rooms and never shares a cell,
	// so a valid offset always exists for a finite set of Rooms.
	for margin := 1; ; margin++ {
		minDX := minPX - blockMaxX - margin
		maxDX := maxPX + margin
		minDY := minPY - blockMaxY - margin
		maxDY := maxPY + margin
		var best placement
		found := false
		for y := minDY; y <= maxDY; y++ {
			for x := minDX; x <= maxDX; x++ {
				off := point{x, y}
				coords := combinedCoords(placed, b, off)
				occupied := make(map[point]bool, len(coords))
				shared := false
				for _, p := range coords {
					if occupied[p] {
						shared = true
						break
					}
					occupied[p] = true
				}
				if shared || !m.clearHard(coords) {
					continue
				}
				if !hasWay {
					if !outsideBoxAndApart(b, off, placed, minPX, maxPX, minPY, maxPY) {
						continue
					}
				}
				c := layoutCost{mapSize: mapSizeCost(coords)}
				if hasWay {
					c = m.cost(coords)
				}
				cand := placement{offset: off, cost: c}
				cand.minX, cand.maxX, cand.minY, _ = bounds(coords)
				if !found || placementLess(cand, best) {
					best, found = cand, true
				}
			}
		}
		if found {
			return best.offset
		}
	}
}

func outsideBoxAndApart(b block, off point, placed map[int]point, minX, maxX, minY, maxY int) bool {
	for _, idx := range b.nodes {
		p := addPoint(b.pos[idx], off)
		if p.x >= minX && p.x <= maxX && p.y >= minY && p.y <= maxY {
			return false
		}
		for _, q := range placed {
			if absInt(p.x-q.x)+absInt(p.y-q.y) == 1 {
				return false
			}
		}
	}
	return true
}

func placementLess(a, b placement) bool {
	if d := compareCost(a.cost, b.cost); d != 0 {
		return d < 0
	}
	// Fixed tie-break: top first, then right, then left-to-right and top-to-bottom
	// offset order. For a block without a way its cost is the map size alone.
	if a.minY != b.minY {
		return a.minY < b.minY
	}
	if a.maxX != b.maxX {
		return a.maxX > b.maxX
	}
	if a.minX != b.minX {
		return a.minX > b.minX
	}
	if a.offset.y != b.offset.y {
		return a.offset.y < b.offset.y
	}
	return a.offset.x < b.offset.x
}

func (m mapModel) trim(coords map[int]point) map[int]point {
	for {
		changed := false
		for _, row := range []bool{true, false} {
			for v := 0; ; v++ {
				axisMax := 0
				occupied := false
				for _, p := range coords {
					val := p.x
					if row {
						val = p.y
					}
					axisMax = max(axisMax, val)
					if val == v {
						occupied = true
					}
				}
				if v > axisMax {
					break
				}
				if occupied {
					continue
				}
				trial := make(map[int]point, len(coords))
				for idx, p := range coords {
					val := p.x
					if row {
						val = p.y
					}
					if val > v {
						if row {
							p.y--
						} else {
							p.x--
						}
					}
					trial[idx] = p
				}
				if m.clearHard(trial) {
					coords = trial
					changed = true
				}
			}
		}
		if !changed {
			return coords
		}
	}
}
