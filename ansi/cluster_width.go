package ansi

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
