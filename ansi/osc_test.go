package ansi_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/iterm2"
)

func TestTextCannotEndAnOSCSequence(t *testing.T) {
	builders := map[string]func(string) string{
		"icon name and title":   ansi.SetIconNameWindowTitle,
		"icon name":             ansi.SetIconName,
		"title":                 ansi.SetWindowTitle,
		"link":                  func(s string) string { return ansi.SetHyperlink(s) },
		"link parameter":        func(s string) string { return ansi.SetHyperlink("https://example.com", s) },
		"notification":          ansi.Notify,
		"desktop notification":  func(s string) string { return ansi.DesktopNotification(s) },
		"notification metadata": func(s string) string { return ansi.DesktopNotification("hi", s) },
		"urxvt extension":       func(s string) string { return ansi.URxvtExt(s) },
		"urxvt parameter":       func(s string) string { return ansi.URxvtExt("notify", s) },
		"pointer shape":         ansi.SetPointerShape,
		"shell integration":     func(s string) string { return ansi.FinalTerm(s) },
		"foreground":            ansi.SetForegroundColor,
		"background":            ansi.SetBackgroundColor,
		"cursor color":          ansi.SetCursorColor,
		"iTerm2":                func(s string) string { return ansi.ITerm2(s) },
		"iTerm2 file name":      func(s string) string { return ansi.ITerm2(iterm2.File{Name: s}) },
		"iTerm2 file size":      func(s string) string { return ansi.ITerm2(iterm2.File{Width: s}) },
		"working directory":     func(s string) string { return ansi.NotifyWorkingDirectory("localhost", s) },
	}
	for name, build := range builders {
		for _, end := range []string{"\x07", "\x1b\\", "\x18", "\x1a", "\u009c", "\x9c", "\xc2\x1b\x9c", "\r", "\x00", "\x7f"} {
			got := build("a" + end + "\x1b[2Jb")
			body := strings.TrimSuffix(strings.TrimPrefix(got, "\x1b]"), "\x07")
			if i := strings.IndexFunc(body, func(r rune) bool { return r < ' ' || r >= 0x7f && r <= 0x9f }); i >= 0 || strings.Contains(body, "\x9c") {
				t.Errorf("%s: a control character is left in %q", name, got)
			}
		}
	}
}

func TestOSCTextIsKept(t *testing.T) {
	// Some of these characters contain the byte 0x9c, which is not the control
	// character.
	const text = "✓ 日本語 é ✜ 🎉 ~/code; a:b"
	if got, want := ansi.SetWindowTitle(text), "\x1b]2;"+text+"\x07"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := ansi.Notify("one\ntwo\tthree"), "\x1b]9;one\ntwo\tthree\x07"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHyperlinkParametersCannotChangeTheURI(t *testing.T) {
	got := ansi.SetHyperlink("https://good.example", "id=a;https://evil.example")
	if want := "\x1b]8;id=ahttps://evil.example;https://good.example\x07"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
