package ansi

// clusterWidth returns the width of a cluster for the methods that segment
// text, given the width of its widest character.
func clusterWidth[T string | []byte](m Method, cluster T, widest int) int {
	switch {
	case len(cluster) < 2: //nolint:mnd
		return widest
	case m >= firstRules:
		return m.rules().clusterWidth(string(cluster))
	}
	return graphemeWidth(cluster, widest)
}

// graphemeWidth returns the width of a cluster, given the width of its widest
// character.
func graphemeWidth[T string | []byte](cluster T, widest int) int {
	// Thai and Lao Sara Am joins the consonant before it, but takes a cell of its
	// own in every terminal.
	if n := len(cluster); widest == 1 && n > 3 {
		if last := string(cluster[n-3:]); last == "\u0e33" || last == "\u0eb3" {
			return 2
		}
	}
	return widest
}
