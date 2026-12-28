package roommap

import (
	"sort"
	"strconv"
	"strings"
)

type point struct{ x, y int }

var directionOrder = []string{"north", "south", "east", "west", "up", "down"}

func normalizeDirection(dir string) string {
	d := strings.ToLower(strings.TrimSpace(dir))
	switch d {
	case "north", "south", "east", "west", "up", "down":
		return d
	}
	return ""
}

func reverseDirection(dir string) string {
	switch normalizeDirection(dir) {
	case "north":
		return "south"
	case "south":
		return "north"
	case "east":
		return "west"
	case "west":
		return "east"
	case "up":
		return "down"
	case "down":
		return "up"
	}
	return ""
}

func isStairs(dir string) bool {
	return dir == "up" || dir == "down"
}

func deltaFor(dir string) (point, bool) {
	switch normalizeDirection(dir) {
	case "north", "up":
		return point{0, -1}, true
	case "south", "down":
		return point{0, 1}, true
	case "east":
		return point{1, 0}, true
	case "west":
		return point{-1, 0}, true
	}
	return point{}, false
}

func compareDirection(a, b string) int {
	rank := func(dir string) int {
		d := normalizeDirection(dir)
		for i, known := range directionOrder {
			if d == known {
				return i
			}
		}
		return len(directionOrder)
	}
	ra, rb := rank(a), rank(b)
	if ra != rb {
		return ra - rb
	}
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

func addPoint(a, b point) point { return point{a.x + b.x, a.y + b.y} }

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// layoutArea gives every Room of one area a coarse cell, hidden Rooms included, one
// connected group at a time. Hidden Rooms take part so their exits move visible Rooms
// before empty rows and columns are removed.
func (m mapModel) layoutArea(local []int) map[int]point {
	nodes := append([]int(nil), local...)
	sort.Ints(nodes)
	inArea := make(map[int]bool, len(nodes))
	for _, idx := range nodes {
		inArea[idx] = true
	}
	areaCoords := map[int]point{}
	packed := map[int]bool{}
	for _, start := range nodes {
		if packed[start] {
			continue
		}
		compCoords, compNodes := m.layoutComponent(start, inArea)
		for _, idx := range compNodes {
			areaCoords[idx] = compCoords[idx]
			packed[idx] = true
		}
	}
	return areaCoords
}

type pendingEdge struct {
	from int
	e    adjEntry
}

func (m mapModel) layoutComponent(start int, inArea map[int]bool) (map[int]point, []int) {
	coords := map[int]point{start: {0, 0}}
	occupied := map[point]int{{0, 0}: start}
	seen := map[int]bool{start: true}
	// Exits that agree with the exit back are placed before exits that contradict
	// another, so an agreeing exit keeps its order when both can hold at once.
	queue := []int{start}
	var pending []pendingEdge
	pendingAt := 0
	for {
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, e := range m.adj[u] {
				v := e.to
				if !inArea[v] || seen[v] {
					continue
				}
				if !e.priority {
					pending = append(pending, pendingEdge{from: u, e: e})
					continue
				}
				p := placeRoom(coords, occupied, coords[u], e.dir)
				coords[v] = p
				occupied[p] = v
				seen[v] = true
				queue = append(queue, v)
			}
		}
		placed := false
		for pendingAt < len(pending) {
			pe := pending[pendingAt]
			pendingAt++
			if seen[pe.e.to] || !inArea[pe.e.to] {
				continue
			}
			p := placeRoom(coords, occupied, coords[pe.from], pe.e.dir)
			coords[pe.e.to] = p
			occupied[p] = pe.e.to
			seen[pe.e.to] = true
			queue = append(queue, pe.e.to)
			placed = true
			break
		}
		if !placed && len(queue) == 0 {
			break
		}
	}
	nodes := make([]int, 0, len(coords))
	for idx := range coords {
		nodes = append(nodes, idx)
	}
	sort.Ints(nodes)
	return coords, nodes
}

func placeRoom(coords map[int]point, occupied map[point]int, origin point, dir string) point {
	d := normalizeDirection(dir)
	if d == "" {
		for _, free := range []string{"east", "west", "south", "north"} {
			delta, _ := deltaFor(free)
			target := addPoint(origin, delta)
			if _, taken := occupied[target]; !taken {
				return target
			}
		}
		delta, _ := deltaFor("east")
		return insertRoom(coords, occupied, addPoint(origin, delta), delta)
	}
	delta, _ := deltaFor(d)
	target := addPoint(origin, delta)
	if _, taken := occupied[target]; !taken {
		return target
	}
	if d == "up" || d == "down" {
		alts := []string{"east", "west"}
		if d == "up" {
			alts = append(alts, "south")
		} else {
			alts = append(alts, "north")
		}
		for _, alt := range alts {
			ad, _ := deltaFor(alt)
			p := addPoint(origin, ad)
			if _, taken := occupied[p]; !taken {
				return p
			}
		}
	}
	return insertRoom(coords, occupied, target, delta)
}

// insertRoom pushes rooms at and beyond target one cell along delta, then returns
// target.
func insertRoom(coords map[int]point, occupied map[point]int, target, delta point) point {
	keys := make([]int, 0, len(coords))
	for idx := range coords {
		keys = append(keys, idx)
	}
	sort.Ints(keys)
	for _, idx := range keys {
		p := coords[idx]
		shift := false
		switch {
		case delta.x > 0:
			shift = p.x >= target.x
		case delta.x < 0:
			shift = p.x <= target.x
		case delta.y > 0:
			shift = p.y >= target.y
		case delta.y < 0:
			shift = p.y <= target.y
		}
		if shift {
			coords[idx] = addPoint(p, delta)
		}
	}
	clear(occupied)
	for idx, p := range coords {
		occupied[p] = idx
	}
	return target
}

func isBetween(p, a, b point) bool {
	if p == a || p == b {
		return false
	}
	minX, maxX := a.x, b.x
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := a.y, b.y
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	if p.x < minX || p.x > maxX || p.y < minY || p.y > maxY {
		return false
	}
	cross := int64(b.x-a.x)*int64(p.y-a.y) - int64(b.y-a.y)*int64(p.x-a.x)
	return cross == 0
}

func countPassThrough(coords map[int]point, nodes []int, edges []edge) int {
	count := 0
	for _, e := range edges {
		a, b := coords[e.a], coords[e.b]
		for _, idx := range nodes {
			if idx == e.a || idx == e.b {
				continue
			}
			if isBetween(coords[idx], a, b) {
				count++
			}
		}
	}
	return count
}

func firstPassThrough(coords map[int]point, nodes []int, edges []edge) (edge, int, bool) {
	for _, e := range edges {
		a, b := coords[e.a], coords[e.b]
		for _, idx := range nodes {
			if idx == e.a || idx == e.b {
				continue
			}
			if isBetween(coords[idx], a, b) {
				return e, idx, true
			}
		}
	}
	return edge{}, 0, false
}

func satisfiesConstraints(coords map[int]point, constraints []orderConstraint) bool {
	for _, c := range constraints {
		a, b := coords[c.less], coords[c.greater]
		if c.axis == 0 {
			if !(a.x < b.x) {
				return false
			}
		} else if !(a.y < b.y) {
			return false
		}
	}
	return true
}

// repairPassThrough moves a Room off the line of a way that does not join it. Each
// move lowers the number of such cases and keeps agreeing exits in order. If no
// nearby cell lowers it, the area gets a dense fallback layout.
func repairPassThrough(coords map[int]point, nodes []int, edges []edge, constraints []orderConstraint) {
	if len(nodes) < 3 {
		return
	}
	sort.Ints(nodes)
	violations := countPassThrough(coords, nodes, edges)
	for violations > 0 {
		_, inter, ok := firstPassThrough(coords, nodes, edges)
		if !ok {
			return
		}
		moved := false
		minX, maxX, minY, maxY := bounds(coords, nodes)
		occupied := make(map[point]bool, len(nodes))
		for _, idx := range nodes {
			occupied[coords[idx]] = true
		}
		const margin = 3
		old := coords[inter]
		bestCandidate := old
		bestCount := violations
		bestDistance := 0
		for y := minY - margin; y <= maxY+margin; y++ {
			for x := minX - margin; x <= maxX+margin; x++ {
				candidate := point{x, y}
				if occupied[candidate] {
					continue
				}
				coords[inter] = candidate
				next := countPassThrough(coords, nodes, edges)
				okConstraint := satisfiesConstraints(coords, constraints)
				coords[inter] = old
				if !okConstraint || next >= violations {
					continue
				}
				distance := absInt(candidate.x-old.x) + absInt(candidate.y-old.y)
				if next < bestCount || (next == bestCount && distance < bestDistance) {
					bestCandidate = candidate
					bestCount = next
					bestDistance = distance
				}
			}
		}
		if bestCandidate != old {
			coords[inter] = bestCandidate
			violations = bestCount
			moved = true
		}
		if !moved {
			fallback := fallbackDenseCoords(nodes, edges, constraints)
			for idx, p := range fallback {
				coords[idx] = p
			}
			return
		}
	}
}

// compressCoords turns the raw layout of the given nodes into dense grid positions:
// the columns and rows that no node uses are removed.
func compressCoords(raw map[int]point, nodes []int) map[int]point {
	cols := make([]int, 0, len(nodes))
	rows := make([]int, 0, len(nodes))
	for _, idx := range nodes {
		p := raw[idx]
		cols = append(cols, p.x)
		rows = append(rows, p.y)
	}
	cols = sortedUnique(cols)
	rows = sortedUnique(rows)
	colRank := rankMap(cols)
	rowRank := rankMap(rows)
	out := make(map[int]point, len(nodes))
	for _, idx := range nodes {
		p := raw[idx]
		out[idx] = point{colRank[p.x], rowRank[p.y]}
	}
	return out
}

// finalCoords lays out the visible nodes on a dense grid. Each connected group is
// repaired on its own, then packed beside the others without an empty row or column
// and without touching another group. No way may pass through a Room that it does not
// join, and agreeing exits keep their order.
func finalCoords(raw map[int]point, nodes []int, edges []edge, constraints []orderConstraint, compOf map[int]int) map[int]point {
	nodes = append([]int(nil), nodes...)
	sort.Ints(nodes)
	if len(nodes) == 0 {
		return map[int]point{}
	}
	groups := map[int][]int{}
	for _, idx := range nodes {
		label := compOf[idx]
		groups[label] = append(groups[label], idx)
	}
	labels := make([]int, 0, len(groups))
	for label := range groups {
		labels = append(labels, label)
	}
	sort.Slice(labels, func(i, j int) bool {
		return groups[labels[i]][0] < groups[labels[j]][0]
	})
	area := map[int]point{}
	var packedEdges []edge
	var packedConstraints []orderConstraint
	for _, label := range labels {
		group := groups[label]
		groupSet := make(map[int]bool, len(group))
		for _, idx := range group {
			groupSet[idx] = true
		}
		var groupEdges []edge
		for _, e := range edges {
			if groupSet[e.a] && groupSet[e.b] {
				groupEdges = append(groupEdges, e)
			}
		}
		var groupConstraints []orderConstraint
		for _, c := range constraints {
			if groupSet[c.less] && groupSet[c.greater] {
				groupConstraints = append(groupConstraints, c)
			}
		}
		shape := repairComponent(raw, group, groupEdges, groupConstraints)
		if len(area) == 0 {
			for idx, p := range shape {
				area[idx] = p
			}
		} else {
			edgesSoFar := append(append([]edge(nil), packedEdges...), groupEdges...)
			constraintsSoFar := append(append([]orderConstraint(nil), packedConstraints...), groupConstraints...)
			area = packDenseComponent(area, shape, edgesSoFar, constraintsSoFar)
		}
		packedEdges = append(packedEdges, groupEdges...)
		packedConstraints = append(packedConstraints, groupConstraints...)
	}
	return area
}

func repairComponent(raw map[int]point, nodes []int, edges []edge, constraints []orderConstraint) map[int]point {
	sub := make(map[int]point, len(nodes))
	for _, idx := range nodes {
		sub[idx] = raw[idx]
	}
	coords := compressCoords(sub, nodes)
	if len(nodes) < 3 {
		return coords
	}
	seen := map[string]bool{}
	for iter := 0; iter < 64; iter++ {
		if countPassThrough(coords, nodes, edges) == 0 && satisfiesConstraints(coords, constraints) {
			return coords
		}
		key := coordKey(coords, nodes)
		if seen[key] {
			break
		}
		seen[key] = true
		repairPassThrough(coords, nodes, edges, constraints)
		coords = compressCoords(coords, nodes)
	}
	return fallbackDenseCoords(nodes, edges, constraints)
}

// packDenseComponent places one group in the smallest dense grid that keeps it apart
// from every other group and keeps every way clear.
func packDenseComponent(area, shape map[int]point, edges []edge, constraints []orderConstraint) map[int]point {
	normalizeCoords(shape)
	normalizeCoords(area)
	areaNodes := make([]int, 0, len(area))
	for idx := range area {
		areaNodes = append(areaNodes, idx)
	}
	sort.Ints(areaNodes)
	shapeNodes := make([]int, 0, len(shape))
	for idx := range shape {
		shapeNodes = append(shapeNodes, idx)
	}
	sort.Ints(shapeNodes)
	aMinX, aMaxX, aMinY, aMaxY := bounds(area, areaNodes)
	_, cMaxX, _, cMaxY := bounds(shape, shapeNodes)
	areaCells := make(map[point]bool, len(area))
	for _, p := range area {
		areaCells[p] = true
	}
	ortho := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	allNodes := append(append([]int(nil), areaNodes...), shapeNodes...)
	type candidate struct {
		dx, dy           int
		cost, minY, minX int
		ok               bool
	}
	better := func(a, b candidate) bool {
		if !b.ok {
			return true
		}
		if a.cost != b.cost {
			return a.cost < b.cost
		}
		if a.minY != b.minY {
			return a.minY < b.minY
		}
		if a.minX != b.minX {
			return a.minX > b.minX
		}
		if a.dx != b.dx {
			return a.dx < b.dx
		}
		return a.dy < b.dy
	}
	best := candidate{}
	// The range keeps the global columns and rows dense: the shifted shape touches or
	// overlaps the area's column and row span.
	for dy := aMinY - cMaxY - 1; dy <= aMaxY+1; dy++ {
		for dx := aMinX - cMaxX - 1; dx <= aMaxX+1; dx++ {
			if !shapeClear(areaCells, shape, shapeNodes, dx, dy, ortho) {
				continue
			}
			trial := make(map[int]point, len(area)+len(shape))
			for idx, p := range area {
				trial[idx] = p
			}
			for _, idx := range shapeNodes {
				p := shape[idx]
				trial[idx] = point{p.x + dx, p.y + dy}
			}
			if countPassThrough(trial, allNodes, edges) != 0 {
				continue
			}
			if !satisfiesConstraints(trial, constraints) {
				continue
			}
			minX, minY := 0, 0
			if dx < 0 {
				minX = dx
			}
			if dy < 0 {
				minY = dy
			}
			maxX := aMaxX
			if dx+cMaxX > maxX {
				maxX = dx + cMaxX
			}
			maxY := aMaxY
			if dy+cMaxY > maxY {
				maxY = dy + cMaxY
			}
			width := maxX - minX + 1
			height := maxY - minY + 1
			c := candidate{dx: dx, dy: dy, cost: max(width*16, height*10), minY: minY, minX: minX, ok: true}
			if better(c, best) {
				best = c
			}
		}
	}
	if !best.ok {
		// The packed layout has no free spot that keeps every line and order; fall
		// back to this group's own shape below the area, still a valid dense map.
		best = candidate{dx: aMinX, dy: aMaxY - cMaxY, ok: true}
	}
	out := make(map[int]point, len(area)+len(shape))
	for idx, p := range area {
		out[idx] = p
	}
	for _, idx := range shapeNodes {
		p := shape[idx]
		out[idx] = point{p.x + best.dx, p.y + best.dy}
	}
	normalizeCoords(out)
	return out
}

func shapeClear(areaCells map[point]bool, shape map[int]point, shapeNodes []int, dx, dy int, ortho []point) bool {
	for _, idx := range shapeNodes {
		p := shape[idx]
		q := point{p.x + dx, p.y + dy}
		if areaCells[q] {
			return false
		}
		for _, d := range ortho {
			if areaCells[addPoint(q, d)] {
				return false
			}
		}
	}
	return true
}

func coordKey(coords map[int]point, nodes []int) string {
	var b strings.Builder
	for _, idx := range nodes {
		p := coords[idx]
		b.WriteString(strconv.Itoa(idx))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(p.x))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.y))
		b.WriteByte(';')
	}
	return b.String()
}

func fallbackDenseCoords(nodes []int, edges []edge, constraints []orderConstraint) map[int]point {
	n := len(nodes)
	nodeSet := make(map[int]bool, n)
	for _, idx := range nodes {
		nodeSet[idx] = true
	}
	var active []orderConstraint
	for _, c := range constraints {
		if nodeSet[c.less] && nodeSet[c.greater] {
			active = append(active, c)
		}
	}
	// A deterministic shuffle search over dense permutations that keep the agreeing
	// exits in order. Each trial has one Room per column and row.
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return seed
	}
	var lastCoords map[int]point
	for trial := 0; trial < 5000; trial++ {
		xs, okX := topoOrder(nodes, active, 0, next)
		ys, okY := topoOrder(nodes, active, 1, next)
		if !okX || !okY {
			break
		}
		coords := make(map[int]point, n)
		for i, idx := range nodes {
			coords[idx] = point{xs[i], ys[i]}
		}
		lastCoords = coords
		if countPassThrough(coords, nodes, edges) == 0 {
			return coords
		}
	}
	if lastCoords != nil {
		// The agreeing orders can hold but those trials all crossed a Room; keep
		// searching dense permutations for one that holds them and stays clear.
		if coords, ok := searchConstrainedDense(nodes, active, edges); ok {
			return coords
		}
	}
	// The agreeing exits contradict each other, or no ordered grid was found.
	// Place the Rooms on a permutation with no three in a line, so no way can
	// cross a Room, and still end.
	if coords, ok := noThreeInLineCoords(nodes); ok {
		return coords
	}
	// Last resort: still a dense grid, so every caller gets a map and Build ends.
	coords := make(map[int]point, n)
	for i, idx := range nodes {
		coords[idx] = point{i, i}
	}
	return coords
}

// searchConstrainedDense searches permutations that keep the agreeing orders and
// leave every way clear. It is deterministic and bounded, and is only reached when
// the quick trials above found no layout.
func searchConstrainedDense(nodes []int, constraints []orderConstraint, edges []edge) (map[int]point, bool) {
	n := len(nodes)
	seed := uint64(0x2545f4914f6cdd1d)
	next := func() uint64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return seed
	}
	for trial := 0; trial < 20000; trial++ {
		xs, okX := topoOrder(nodes, constraints, 0, next)
		ys, okY := topoOrder(nodes, constraints, 1, next)
		if !okX || !okY {
			return nil, false
		}
		coords := make(map[int]point, n)
		for i, idx := range nodes {
			coords[idx] = point{xs[i], ys[i]}
		}
		if countPassThrough(coords, nodes, edges) == 0 {
			return coords, true
		}
	}
	return nil, false
}

// noThreeInLineCoords finds a dense permutation where no three Rooms lie on one
// line. Any way then misses every Room it does not join.
func noThreeInLineCoords(nodes []int) (map[int]point, bool) {
	n := len(nodes)
	ys := make([]int, n)
	used := make([]bool, n)
	var place func(x int) bool
	place = func(x int) bool {
		if x == n {
			return true
		}
		for y := 0; y < n; y++ {
			if used[y] {
				continue
			}
			ok := true
			for i := 0; i < x && ok; i++ {
				for j := i + 1; j < x; j++ {
					if (j-i)*(y-ys[i])-(ys[j]-ys[i])*(x-i) == 0 {
						ok = false
						break
					}
				}
			}
			if !ok {
				continue
			}
			ys[x] = y
			used[y] = true
			if place(x + 1) {
				return true
			}
			used[y] = false
		}
		return false
	}
	if !place(0) {
		return nil, false
	}
	coords := make(map[int]point, n)
	for x, idx := range nodes {
		coords[idx] = point{x, ys[x]}
	}
	return coords, true
}

// topoOrder gives every node in nodes a distinct rank 0..len-1 so that every constraint
// on axis holds. It returns false when those constraints cycle.
func topoOrder(nodes []int, constraints []orderConstraint, axis int, next func() uint64) ([]int, bool) {
	n := len(nodes)
	index := make(map[int]int, n)
	for i, idx := range nodes {
		index[idx] = i
	}
	out := make([][]int, n)
	indeg := make([]int, n)
	for _, c := range constraints {
		if c.axis != axis {
			continue
		}
		a, okA := index[c.less]
		b, okB := index[c.greater]
		if !okA || !okB || a == b {
			continue
		}
		out[a] = append(out[a], b)
		indeg[b]++
	}
	ranks := make([]int, n)
	placed := make([]bool, n)
	done := 0
	for done < n {
		var zero []int
		for i := 0; i < n; i++ {
			if !placed[i] && indeg[i] == 0 {
				zero = append(zero, i)
			}
		}
		if len(zero) == 0 {
			return nil, false
		}
		pick := zero[int(next()%uint64(len(zero)))]
		placed[pick] = true
		ranks[pick] = done
		done++
		for _, to := range out[pick] {
			indeg[to]--
		}
	}
	return ranks, true
}

func bounds(coords map[int]point, nodes []int) (minX, maxX, minY, maxY int) {
	first := coords[nodes[0]]
	minX, maxX, minY, maxY = first.x, first.x, first.y, first.y
	for _, idx := range nodes[1:] {
		p := coords[idx]
		if p.x < minX {
			minX = p.x
		}
		if p.x > maxX {
			maxX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}
	return
}

func normalizeCoords(coords map[int]point) {
	if len(coords) == 0 {
		return
	}
	minX, minY := 0, 0
	first := true
	for _, p := range coords {
		if first {
			minX, minY = p.x, p.y
			first = false
			continue
		}
		if p.x < minX {
			minX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
	}
	if minX == 0 && minY == 0 {
		return
	}
	for idx, p := range coords {
		coords[idx] = point{p.x - minX, p.y - minY}
	}
}
