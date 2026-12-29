package roommap

type point struct{ x, y int }

func (p point) plus(q point) point { return point{p.x + q.x, p.y + q.y} }

func abs(v int) int { return max(v, -v) }

// box is the smallest rectangle around some cells.
type box struct{ min, max point }

func boxOf(cells []point) box {
	b := box{cells[0], cells[0]}
	for _, c := range cells {
		b.min = point{min(b.min.x, c.x), min(b.min.y, c.y)}
		b.max = point{max(b.max.x, c.x), max(b.max.y, c.y)}
	}
	return b
}

func (b box) holds(c point) bool {
	return c.x >= b.min.x && c.x <= b.max.x && c.y >= b.min.y && c.y <= b.max.y
}

// through is true when the line from a to z runs through the middle of a cell.
func through(cell, a, z point) bool {
	return (z.x-a.x)*(cell.y-a.y) == (z.y-a.y)*(cell.x-a.x) && boxOf([]point{a, z}).holds(cell)
}

// closeTo is true when the line from a to z touches the box that a Room fills in its cell:
// 0.4 of a column and 0.35 of a row to each side of the middle, which follow from the
// padding and the gaps in assets/dashboard-room-map.js.
func closeTo(cell, a, z point) bool {
	from, to := 0.0, 1.0
	for _, axis := range [2]struct{ start, step, half float64 }{
		{float64(a.x - cell.x), float64(z.x - a.x), 0.4},
		{float64(a.y - cell.y), float64(z.y - a.y), 0.35},
	} {
		if axis.step == 0 {
			if axis.start < -axis.half || axis.start > axis.half {
				return false
			}
			continue
		}
		enter, leave := (-axis.half-axis.start)/axis.step, (axis.half-axis.start)/axis.step
		from, to = max(from, min(enter, leave)), min(to, max(enter, leave))
	}
	return from <= to
}
