package bootstrap

func ActiveVisitors(a *App) int {
	if a == nil || a.visitors == nil {
		return 0
	}
	return a.visitors.ActiveCount()
}
