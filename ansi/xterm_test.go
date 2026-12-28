package ansi

import "testing"

func TestKeyModifierOptions(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"set", KeyModifierOptions(4, 2), "\x1b[>4;2m"},
		{"set to zero", KeyModifierOptions(4, 0), "\x1b[>4;0m"},
		{"set resource zero", KeyModifierOptions(0, 1), "\x1b[>0;1m"},
		{"reset", KeyModifierOptions(4), "\x1b[>4m"},
		{"reset resource zero", KeyModifierOptions(0), "\x1b[>0m"},
		{"negative value resets", KeyModifierOptions(4, -1), "\x1b[>4m"},
		{"set alias", SetKeyModifierOptions(4, 0), "\x1b[>4;0m"},
		{"reset alias", ResetKeyModifierOptions(4), "\x1b[>4m"},
		{"query", QueryKeyModifierOptions(4), "\x1b[?4m"},
		{"query resource zero", QueryKeyModifierOptions(0), "\x1b[?0m"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}
