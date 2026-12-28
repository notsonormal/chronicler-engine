package roommap

import "strings"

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

func isCompass(dir string) bool {
	return dir == "north" || dir == "south" || dir == "east" || dir == "west"
}

func isStairs(dir string) bool {
	return dir == "up" || dir == "down"
}

func deltaFor(dir string) point {
	switch normalizeDirection(dir) {
	case "north":
		return point{0, -1}
	case "south":
		return point{0, 1}
	case "east":
		return point{1, 0}
	case "west":
		return point{-1, 0}
	}
	return point{}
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
