package vt

import (
	"image/color"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestEraseEntireDisplayBackground(t *testing.T) {
	const width, height = 8, 3
	for _, tc := range []struct {
		name, sgr string
		bg        color.Color
	}{
		{"current background", "\x1b[1;31;48;2;30;30;46m", color.RGBA{R: 30, G: 30, B: 46, A: 255}},
		{"default background", "\x1b[1;31;49m", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := NewEmulator(width, height)
			e.WriteString("old\r\n\x1b[44mA橋\r\n\r\nZ")
			e.WriteString("\x1b[2;4H" + tc.sgr + "\x1b[2J")
			for y := range height {
				for x := range width {
					want := uv.EmptyCell
					want.Style.Bg = tc.bg
					got := e.CellAt(x, y)
					if got == nil || !got.Equal(&want) {
						t.Fatalf("cell (%d,%d) = %#v, want %#v", x, y, got, &want)
					}
				}
			}
			if pos := e.CursorPosition(); pos != uv.Pos(3, 1) {
				t.Errorf("cursor = %v, want (3,1)", pos)
			}
			if got := e.ScrollbackLen(); got != 3 {
				t.Fatalf("scrollback length = %d, want 3 (one previous, two nonempty erased lines)", got)
			}
			for y, want := range []string{"o", "A", "Z"} {
				if got := e.ScrollbackCellAt(0, y); got == nil || got.Content != want {
					t.Errorf("scrollback cell (0,%d) = %+v, want %q", y, got, want)
				}
			}
		})
	}
}
