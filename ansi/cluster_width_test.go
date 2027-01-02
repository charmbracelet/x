package ansi

import "testing"

// Widths measured in seven terminals, which all agree on these.
func TestThaiAndKoreanWidth(t *testing.T) {
	for _, tt := range []struct {
		name, text string
		want       int
	}{
		{"thai sara am", "กำ", 2},
		{"thai sara am after a tone mark", "น้ำ", 2},
		{"lao sara am", "ກຳ", 2},
		{"sara am alone", "\u0e33", 1},
		{"thai without it", "กิ", 1},
		{"korean letters", "\u1112\u1161\u11ab", 2},
		{"korean old letters", "\u1112\u1161\ud7cb", 2},
		{"korean syllable", "한", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := StringWidth(tt.text); got != tt.want {
				t.Errorf("StringWidth(%q) = %d, want %d", tt.text, got, tt.want)
			}
			if got := StringWidthWc(tt.text); got != tt.want {
				t.Errorf("StringWidthWc(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}
