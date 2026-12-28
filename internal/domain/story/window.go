package story

// RoomHeaders gives, for each Row, the Room name to show above it: the name when it
// differs from the Row before, else empty. A Row with no known Room resets the run.
func RoomHeaders(roomNames []string) []string {
	shown := make([]string, len(roomNames))
	before := ""
	for i, name := range roomNames {
		if name != "" && name != before {
			shown[i] = name
		}
		before = name
	}
	return shown
}
