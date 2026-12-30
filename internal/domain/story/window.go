package story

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
