package ansi

import (
	"bytes"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi/parser"
)

// Strip removes ANSI escape codes from a string.
func Strip(s string) string {
	var (
		buf    bytes.Buffer         // buffer for collecting printable characters
		ri     int                  // rune index
		rw     int                  // rune width
		pstate = parser.GroundState // initial state
	)

	// This implements a subset of the Parser to only collect runes and
	// printable characters.
	for i := range len(s) {
		if pstate == parser.Utf8State {
			// During this state, collect rw bytes to form a valid rune in the
			// buffer. After getting all the rune bytes into the buffer,
			// transition to GroundState and reset the counters.
			buf.WriteByte(s[i])
			ri++
			if ri < rw {
				continue
			}
			pstate = parser.GroundState
			ri = 0
			rw = 0
			continue
		}

		state, action := parser.Table.Transition(pstate, s[i])
		switch action {
		case parser.CollectAction:
			if state == parser.Utf8State {
				// This action happens when we transition to the Utf8State.
				rw = utf8ByteLen(s[i])
				buf.WriteByte(s[i])
				ri++
			}
		case parser.PrintAction, parser.ExecuteAction:
			// collects printable ASCII and non-printable characters
			buf.WriteByte(s[i])
		}

		// Transition to the next state.
		// The Utf8State is managed separately above.
		if pstate != parser.Utf8State {
			pstate = state
		}
	}

	return buf.String()
}

// StringWidth returns the width of a string in cells. This is the number of
// cells that the string will occupy when printed in a terminal. ANSI escape
// codes are ignored and wide characters (such as East Asians and emojis) are
// accounted for.
// This treats the text as a sequence of grapheme clusters.
func StringWidth(s string) int {
	return stringWidth(GraphemeWidth, s)
}

// StringWidthWc returns the width of a string in cells. This is the number of
// cells that the string will occupy when printed in a terminal. ANSI escape
// codes are ignored and wide characters (such as East Asians and emojis) are
// accounted for.
// This treats the text as a sequence of wide characters and runes.
func StringWidthWc(s string) int {
	return stringWidth(WcWidth, s)
}

func stringWidth(m Method, s string) int {
	if s == "" {
		return 0
	}

	var (
		pstate = parser.GroundState // initial state
		width  int
	)

	for i := 0; i < len(s); i++ {
		// A printable ASCII byte followed by another ASCII byte, or by nothing,
		// is a grapheme of its own and one cell wide under either method, so it
		// needs no segmenting. A UTF-8 byte after it could join it, as in 1️⃣.
		if pstate == parser.GroundState && s[i] >= 0x20 && s[i] < 0x7f &&
			(i+1 == len(s) || s[i+1] < utf8.RuneSelf) {
			width++
			continue
		}

		state, action := parser.Table.Transition(pstate, s[i])
		if action == parser.PrintAction || state == parser.Utf8State {
			if m == WcWidth {
				// Wcwidth sums codepoints, so where the cluster boundaries
				// fall makes no difference to the total. Skipping the
				// segmentation is a good deal cheaper.
				r, size := utf8.DecodeRuneInString(s[i:])
				width += wcRuneWidth(r)
				i += size - 1
				pstate = parser.GroundState
				continue
			}

			// Text up to the next control or escape is measured in one go:
			// segmenting it from its start finds the clusters one by one would.
			if j, ok := textEnd(s, i); ok && j > i {
				width += dwOptions.String(s[i:j])
				i = j - 1
				pstate = parser.GroundState
				continue
			}

			cluster, w := FirstGraphemeCluster(s[i:], m)
			width += w

			i += len(cluster) - 1
			pstate = parser.GroundState
			continue
		}

		if action == parser.PrintAction {
			width++
		}

		pstate = state
	}

	return width
}

// textEnd returns where the text that starts at s[i] ends: at the first C0 or
// C1 control, DEL, or the end of s, a boundary of every cluster. It returns
// false when an invalid UTF-8 byte comes first, which segmenting can join to
// the cluster before it.
func textEnd(s string, i int) (int, bool) {
	for i < len(s) {
		b := s[i]
		if b < utf8.RuneSelf {
			if b < 0x20 || b == 0x7f {
				return i, true
			}
			i++
			continue
		}

		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return i, false
		}
		if r < 0xa0 {
			return i, true
		}
		i += size
	}

	return i, true
}
