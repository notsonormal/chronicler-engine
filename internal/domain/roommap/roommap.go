// Package roommap builds the local Room map of a Game from its World and the active
// Swipe state of every Message. It knows no pixels, markup or storage.
package roommap

import (
	"slices"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const onTheRoadID = ident.RoomID("added_on_the_road")

// Room is one visible Room on the local map, at a grid cell. A label leaves out the
// prefix before ": ".
type Room struct {
	ID        ident.RoomID
	Name      string
	Column    int
	Row       int
	Here      bool
	Highlight bool
	Added     bool
}

// Way is a line between two visible Rooms of the local map.
type Way struct {
	From   ident.RoomID
	To     ident.RoomID
	Stairs bool
	Added  bool
}

// Place is one other map that has a visible Room. Highlight is true when a current
// Objective points into it.
type Place struct {
	Name      string
	Highlight bool
}

// Map is the finished local Room map. OnTheRoad is true when the player is between
// places: Title says "On the Road" and there are no Rooms or Ways.
type Map struct {
	Title     string
	OnTheRoad bool
	Rooms     []Room
	Ways      []Way
	Places    []Place
}

type regionInfo struct {
	name   string
	hidden bool
}

type node struct {
	id         ident.RoomID
	name       string
	label      string
	regionID   ident.RegionID
	regionName string
	hidden     bool
	regionHide bool
	added      bool
	joins      ident.RoomID
	direction  string
	exits      []exit
}

type exit struct {
	dir string
	to  ident.RoomID
}

type edgeKey struct{ a, b int }

type edge struct {
	a, b   int
	stairs bool
	added  bool
}

type compEntry struct {
	to     int
	dir    string
	agreed bool
}

type hint struct {
	from int
	to   int
	dir  string
}

type area struct {
	root  int
	nodes []int
}

type goals struct {
	rooms   map[ident.RoomID]bool
	regions map[ident.RegionID]bool
}

type mapModel struct {
	current    story.SwipeState
	states     []story.SwipeState
	objectives []world.Objective
	nodes      []node
	nodeByID   map[ident.RoomID]int
	regions    map[ident.RegionID]regionInfo
	regionOf   map[ident.RegionID][]int
	compAdj    [][]compEntry
	edges      []edge
	hints      []hint
	areaRoot   []int
}

// Build returns the Room map for the last Swipe state, showing what the active Swipe
// states of the Game have revealed.
func Build(w world.World, states []story.SwipeState) Map {
	if len(states) == 0 {
		return Map{}
	}
	m := newMapModel(w, states)
	hereID := m.current.CurrentRoomID
	hereIdx, hereOK := m.nodeByID[hereID]
	onRoad := !hereOK && hereID == onTheRoadID
	if len(m.nodes) == 0 {
		if onRoad {
			return Map{Title: "On the Road", OnTheRoad: true}
		}
		return Map{}
	}
	if !onRoad && !hereOK {
		return Map{}
	}
	visible := m.visibleNodes()
	currentGoals := m.currentGoals()
	areas := m.areaList()

	var out Map
	localRoot := -1
	hereRegion := ident.RegionID("")
	if onRoad {
		out.OnTheRoad = true
		out.Title = "On the Road"
	} else {
		localRoot = m.areaRoot[hereIdx]
		hereRegion = m.nodes[hereIdx].regionID
		local := m.nodesInArea(areas, localRoot)
		out.Title = m.areaName(local, visible)
		m.buildLocal(&out, local, visible, hereIdx, hereRegion, currentGoals)
	}

	for _, a := range areas {
		if a.root == localRoot {
			continue
		}
		vis := m.visibleInArea(a.nodes, visible)
		if len(vis) == 0 {
			continue
		}
		highlight := false
		for _, idx := range vis {
			if m.highlights(idx, hereIdx, hereRegion, currentGoals) {
				highlight = true
				break
			}
		}
		out.Places = append(out.Places, Place{Name: m.areaName(a.nodes, visible), Highlight: highlight})
	}
	sort.SliceStable(out.Places, func(i, j int) bool {
		return out.Places[i].Highlight && !out.Places[j].Highlight
	})
	return out
}

func newMapModel(w world.World, states []story.SwipeState) mapModel {
	m := mapModel{
		current:    states[len(states)-1],
		states:     states,
		objectives: w.Objectives,
		nodeByID:   map[ident.RoomID]int{},
		regions:    map[ident.RegionID]regionInfo{},
		regionOf:   map[ident.RegionID][]int{},
	}
	for _, region := range w.Map.Regions {
		info := regionInfo{name: region.Name, hidden: region.Hidden}
		m.regions[region.ID] = info
		for _, room := range region.Rooms {
			if _, dup := m.nodeByID[room.ID]; dup {
				continue
			}
			idx := len(m.nodes)
			m.nodeByID[room.ID] = idx
			exits := make([]exit, 0, len(room.Exits))
			for dir, to := range room.Exits {
				exits = append(exits, exit{dir: dir, to: to})
			}
			sort.Slice(exits, func(i, j int) bool {
				if c := compareDirection(exits[i].dir, exits[j].dir); c != 0 {
					return c < 0
				}
				return exits[i].to < exits[j].to
			})
			m.nodes = append(m.nodes, node{
				id: room.ID, name: room.Name, label: Label(room.Name),
				regionID: region.ID, regionName: region.Name,
				hidden: room.Hidden, regionHide: region.Hidden, exits: exits,
			})
			m.regionOf[region.ID] = append(m.regionOf[region.ID], idx)
		}
	}
	ids := make([]ident.RoomID, 0, len(m.current.AddedRooms))
	for id := range m.current.AddedRooms {
		if id != onTheRoadID {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if _, dup := m.nodeByID[id]; dup {
			continue
		}
		room := m.current.AddedRooms[id]
		info, hasRegion := m.regions[room.RegionID]
		idx := len(m.nodes)
		m.nodeByID[id] = idx
		m.nodes = append(m.nodes, node{
			id: id, name: room.Name, label: Label(room.Name),
			regionID: room.RegionID, regionName: info.name, regionHide: hasRegion && info.hidden,
			added: true, joins: room.Joins, direction: room.Direction,
		})
		if room.RegionID != "" {
			m.regionOf[room.RegionID] = append(m.regionOf[room.RegionID], idx)
		}
	}
	m.buildGraph()
	return m
}

func roomHasExit(room node, dir string, target ident.RoomID) bool {
	if dir == "" {
		return false
	}
	for _, ex := range room.exits {
		if normalizeDirection(ex.dir) == dir && ex.to == target {
			return true
		}
	}
	return false
}

// buildGraph makes the unique ways, the authored exit hints, the compass adjacency
// used for blocks, and the map areas. Rooms of one Region share an area, and so do
// Rooms that an exit or an added Room's join links.
func (m *mapModel) buildGraph() {
	n := len(m.nodes)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[rb] = ra
		}
	}
	regionIDs := make([]ident.RegionID, 0, len(m.regionOf))
	for id := range m.regionOf {
		regionIDs = append(regionIDs, id)
	}
	sort.Slice(regionIDs, func(i, j int) bool { return regionIDs[i] < regionIDs[j] })
	for _, id := range regionIDs {
		list := m.regionOf[id]
		for _, idx := range list[1:] {
			union(list[0], idx)
		}
	}

	m.compAdj = make([][]compEntry, n)
	pairs := map[edgeKey]*edge{}
	addPair := func(a, b int, stairs bool) {
		k := edgeKey{a: min(a, b), b: max(a, b)}
		e, ok := pairs[k]
		if !ok {
			e = &edge{a: k.a, b: k.b}
			pairs[k] = e
		}
		e.stairs = e.stairs || stairs
		e.added = e.added || m.nodes[a].added || m.nodes[b].added
	}
	addCompass := func(from, to int, dir string, agreed bool) {
		if !isCompass(dir) {
			return
		}
		m.compAdj[from] = append(m.compAdj[from], compEntry{to: to, dir: dir, agreed: agreed})
		m.compAdj[to] = append(m.compAdj[to], compEntry{to: from, dir: reverseDirection(dir), agreed: agreed})
	}
	for i, room := range m.nodes {
		if room.added {
			continue
		}
		for _, ex := range room.exits {
			j, ok := m.nodeByID[ex.to]
			if !ok || j == i {
				continue
			}
			union(i, j)
			dir := normalizeDirection(ex.dir)
			addPair(i, j, isStairs(dir))
			agreed := roomHasExit(m.nodes[j], reverseDirection(dir), room.id)
			if dir != "" {
				m.hints = append(m.hints, hint{from: i, to: j, dir: dir})
			}
			addCompass(i, j, dir, agreed)
		}
	}
	for i, room := range m.nodes {
		if !room.added || room.joins == "" {
			continue
		}
		j, ok := m.nodeByID[room.joins]
		if !ok || j == i {
			continue
		}
		union(i, j)
		dir := normalizeDirection(room.direction)
		addPair(i, j, isStairs(dir))
		if dir != "" {
			m.hints = append(m.hints, hint{from: j, to: i, dir: dir})
		}
		addCompass(j, i, dir, false)
	}
	m.edges = make([]edge, 0, len(pairs))
	for _, e := range pairs {
		m.edges = append(m.edges, *e)
	}
	sort.Slice(m.edges, func(i, j int) bool {
		if m.edges[i].a != m.edges[j].a {
			return m.edges[i].a < m.edges[j].a
		}
		return m.edges[i].b < m.edges[j].b
	})
	sort.Slice(m.hints, func(i, j int) bool {
		if m.hints[i].from != m.hints[j].from {
			return m.hints[i].from < m.hints[j].from
		}
		if m.hints[i].to != m.hints[j].to {
			return m.hints[i].to < m.hints[j].to
		}
		return compareDirection(m.hints[i].dir, m.hints[j].dir) < 0
	})
	for i := range m.compAdj {
		entries := m.compAdj[i]
		sort.Slice(entries, func(a, b int) bool {
			if entries[a].to != entries[b].to {
				return entries[a].to < entries[b].to
			}
			if entries[a].agreed != entries[b].agreed {
				return entries[a].agreed
			}
			return compareDirection(entries[a].dir, entries[b].dir) < 0
		})
		m.compAdj[i] = slices.CompactFunc(entries, func(a, b compEntry) bool {
			return a == b
		})
	}
	m.areaRoot = make([]int, n)
	for i := range m.nodes {
		m.areaRoot[i] = find(i)
	}
}

func (m mapModel) visibleNodes() []bool {
	visible := make([]bool, len(m.nodes))
	for _, state := range m.states {
		if idx, ok := m.nodeByID[state.CurrentRoomID]; ok && !m.nodes[idx].added {
			visible[idx] = true
		}
	}
	for i, n := range m.nodes {
		if n.added {
			visible[i] = true
			continue
		}
		if !n.hidden && !n.regionHide {
			visible[i] = true
		}
	}
	for _, obj := range m.objectives {
		if obj.Place == "" {
			continue
		}
		reveals := false
		for _, state := range m.states {
			if s, ok := state.Objectives[obj.Key]; ok && objectiveReveals(s) {
				reveals = true
				break
			}
		}
		if !reveals {
			continue
		}
		if idx, ok := m.nodeByID[ident.RoomID(obj.Place)]; ok && !m.nodes[idx].added {
			visible[idx] = true
		}
		if _, ok := m.regions[ident.RegionID(obj.Place)]; ok {
			for _, idx := range m.regionOf[ident.RegionID(obj.Place)] {
				if !m.nodes[idx].hidden {
					visible[idx] = true
				}
			}
		}
	}
	return visible
}

func objectiveReveals(s story.ObjectiveState) bool {
	if s.Status == story.ObjectiveCurrent || s.Status == story.ObjectiveDone {
		return true
	}
	// A skipped Objective that was current before shows its place; one that went
	// from waiting to skipped shows nothing.
	return s.StartedAt != nil
}

func (m mapModel) currentGoals() goals {
	g := goals{rooms: map[ident.RoomID]bool{}, regions: map[ident.RegionID]bool{}}
	for _, obj := range m.objectives {
		if obj.Place == "" || m.current.Objectives[obj.Key].Status != story.ObjectiveCurrent {
			continue
		}
		if idx, ok := m.nodeByID[ident.RoomID(obj.Place)]; ok && !m.nodes[idx].added {
			g.rooms[ident.RoomID(obj.Place)] = true
		}
		if _, ok := m.regions[ident.RegionID(obj.Place)]; ok {
			g.regions[ident.RegionID(obj.Place)] = true
		}
	}
	return g
}

func (m mapModel) highlights(idx, hereIdx int, hereRegion ident.RegionID, g goals) bool {
	if idx == hereIdx {
		return false
	}
	n := m.nodes[idx]
	if g.rooms[n.id] {
		return true
	}
	if n.regionID != "" && g.regions[n.regionID] {
		// A Region as the place has no highlight while the player is in that Region.
		return n.regionID != hereRegion
	}
	return false
}

func (m mapModel) areaName(nodes []int, visible []bool) string {
	for _, idx := range nodes {
		if !visible[idx] {
			continue
		}
		n := m.nodes[idx]
		if n.regionID != "" {
			if info, ok := m.regions[n.regionID]; ok && info.name != "" {
				return Label(info.name)
			}
		}
		return n.label
	}
	return ""
}

func (m mapModel) areaList() []area {
	byRoot := map[int][]int{}
	for i := range m.nodes {
		byRoot[m.areaRoot[i]] = append(byRoot[m.areaRoot[i]], i)
	}
	roots := make([]int, 0, len(byRoot))
	for r := range byRoot {
		roots = append(roots, r)
	}
	sort.Slice(roots, func(i, j int) bool {
		return m.firstNode(byRoot[roots[i]]) < m.firstNode(byRoot[roots[j]])
	})
	out := make([]area, 0, len(roots))
	for _, r := range roots {
		out = append(out, area{root: r, nodes: byRoot[r]})
	}
	return out
}

func (m mapModel) firstNode(nodes []int) int {
	if len(nodes) == 0 {
		return -1
	}
	best := nodes[0]
	for _, idx := range nodes[1:] {
		if idx < best {
			best = idx
		}
	}
	return best
}

func (m mapModel) nodesInArea(areas []area, root int) []int {
	for _, a := range areas {
		if a.root == root {
			return a.nodes
		}
	}
	return nil
}

func (m mapModel) visibleInArea(nodes []int, visible []bool) []int {
	var out []int
	for _, idx := range nodes {
		if visible[idx] {
			out = append(out, idx)
		}
	}
	sort.Ints(out)
	return out
}

// Label leaves out the prefix before ": ", so "Grey Building: Street" is "Street".
func Label(name string) string {
	if i := strings.LastIndex(name, ": "); i >= 0 && i+2 < len(name) {
		return name[i+2:]
	}
	return name
}

func (m mapModel) buildLocal(out *Map, local []int, visible []bool, hereIdx int, hereRegion ident.RegionID, g goals) {
	coords := m.layoutArea(local, visible)
	vis := m.visibleInArea(local, visible)
	visibleLocal := map[int]bool{}
	for _, idx := range vis {
		visibleLocal[idx] = true
	}
	var localEdges []edge
	for _, e := range m.edges {
		if visibleLocal[e.a] && visibleLocal[e.b] {
			localEdges = append(localEdges, e)
		}
	}
	for _, idx := range vis {
		p := coords[idx]
		n := m.nodes[idx]
		out.Rooms = append(out.Rooms, Room{
			ID: n.id, Name: n.label, Column: p.x, Row: p.y,
			Here: idx == hereIdx, Highlight: m.highlights(idx, hereIdx, hereRegion, g), Added: n.added,
		})
	}
	for _, e := range localEdges {
		out.Ways = append(out.Ways, Way{
			From: m.nodes[e.a].id, To: m.nodes[e.b].id, Stairs: e.stairs, Added: e.added,
		})
	}
}
