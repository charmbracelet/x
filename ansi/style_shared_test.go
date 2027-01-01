package ansi_test

import (
	"image/color"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStylesFromTheSameBaseAreSeparate(t *testing.T) {
	// Appending two attributes to one leaves room for another.
	base := ansi.NewStyle(ansi.AttrBold).Italic(true).Underline(true)
	red := base.ForegroundColor(ansi.Red)
	green := base.ForegroundColor(ansi.Green)
	if got, want := red.String(), "\x1b[1;3;4;31m"; got != want {
		t.Errorf("got red %q, want %q", got, want)
	}
	if got, want := green.String(), "\x1b[1;3;4;32m"; got != want {
		t.Errorf("got green %q, want %q", got, want)
	}
}

func TestVeryDarkColorsStayDark(t *testing.T) {
	// Less than 1/256 of full brightness.
	dark := color.RGBA64{R: 197, G: 80, B: 131, A: 0xffff}
	for name, tt := range map[string]struct{ got, want string }{
		"foreground": {ansi.NewStyle().ForegroundColor(dark).String(), "\x1b[38;2;0;0;0m"},
		"background": {ansi.NewStyle().BackgroundColor(dark).String(), "\x1b[48;2;0;0;0m"},
		"underline":  {ansi.NewStyle().UnderlineColor(dark).String(), "\x1b[58;2;0;0;0m"},
		"dark gray":  {ansi.NewStyle().ForegroundColor(color.RGBA{1, 2, 3, 255}).String(), "\x1b[38;2;1;2;3m"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", name, tt.got, tt.want)
		}
	}
}
