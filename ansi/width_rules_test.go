package ansi

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

func allMethods() []Method {
	methods := []Method{WcWidth, GraphemeWidth}
	for m := firstRules; m < firstRules+ruleMethods; m++ {
		methods = append(methods, m)
	}
	return methods
}

func TestMethodRulesAreDistinct(t *testing.T) {
	seen := map[widthRules]Method{}
	for _, m := range allMethods()[2:] {
		if other, ok := seen[m.rules()]; ok {
			t.Errorf("methods %d and %d both stand for %+v", m, other, m.rules())
		}
		seen[m.rules()] = m
	}
}

// The widths in testdata were measured in the terminals themselves. They are
// one digit for each text, in base 36, or a dash if that wasn't measured.
func TestFindMethodFitsTerminals(t *testing.T) {
	data, err := os.ReadFile("testdata/terminal_widths.json")
	if err != nil {
		t.Fatal(err)
	}
	var measured struct {
		Texts  []string
		Widths map[string]string
	}
	if err := json.Unmarshal(data, &measured); err != nil {
		t.Fatal(err)
	}
	for name, digits := range measured.Widths {
		widths := map[string]int{}
		for i, s := range measured.Texts {
			if w, err := strconv.ParseInt(digits[i:i+1], 36, 0); err == nil {
				widths[s] = int(w)
			}
		}
		wrong := func(m Method) (n int) {
			for s, want := range widths {
				if m.StringWidth(s) != want {
					n++
				}
			}
			return n
		}
		probe := map[string]int{}
		for _, s := range []string{"स्त्री", "कि", "त्र", "❤️", "✌", "✌🏽", "👨‍💻"} {
			probe[s] = widths[s]
		}
		m, ok := FindMethod(probe)
		if !ok {
			t.Errorf("%s: no method", name)
			continue
		}
		n, wc, gr := wrong(m), wrong(WcWidth), wrong(GraphemeWidth)
		t.Logf("%-20s %3d of %d wrong, WcWidth %d, GraphemeWidth %d", name, n, len(widths), wc, gr)
		if n > min(wc, gr) || n*8 > len(widths) {
			t.Errorf("%s: %d of %d are wrong", name, n, len(widths))
		}
	}
}

// Whatever a method does to text, the result has to fit by its own measure.
func TestWidthRulesAgreeWithThemselves(t *testing.T) {
	const limit = 11 // as wide as the widest cluster here
	for _, s := range []string{
		"शोab cd 1️⃣ स्त्री शक्ति",
		"世👍🏽 👨‍👩‍👧‍👦 ❤️ ab ✌🏽cd 🇺🇸",
		"\x1b[31mबि,1️⃣b\x1b[m e\u0301 ไทยกำ",
	} {
		for _, m := range allMethods() {
			var sum int
			var state byte
			for rest := s; rest != ""; {
				_, w, n, next := m.DecodeSequenceInString(rest, state, nil)
				sum, rest, state = sum+w, rest[n:], next
			}
			if got := m.StringWidth(s); got != sum {
				t.Errorf("method %d: %q is %d cells, but decodes to %d", m, s, got, sum)
			}
			for name, out := range map[string]string{
				"Truncate": m.Truncate(s, limit, "…"),
				"Cut":      m.Cut(s, 0, limit),
				"Hardwrap": m.Hardwrap(s, limit, true),
				"Wrap":     m.Wrap(s, limit, ""),
				"Wordwrap": m.Hardwrap(m.Wordwrap(s, limit, ""), limit, true),
			} {
				for line := range strings.SplitSeq(out, "\n") {
					if got := m.StringWidth(line); got > limit {
						t.Errorf("method %d: %s(%q) has a line of %d cells, want at most %d: %q", m, name, s, got, limit, line)
					}
				}
			}
			left := m.Cut(s, 0, limit)
			if got := Strip(left) + Strip(m.TruncateLeft(s, m.StringWidth(left), "")); got != Strip(s) {
				t.Errorf("method %d: the two halves of %q make %q", m, s, got)
			}
		}
	}
}

func TestFindMethod(t *testing.T) {
	texts := []string{"a", "世", "स्त्री", "कि", "❤️", "✌", "✌🏽", "👨‍💻"}
	for _, want := range allMethods() {
		widths := map[string]int{}
		for _, s := range texts {
			widths[s] = want.StringWidth(s)
		}
		m, ok := FindMethod(widths)
		if !ok {
			t.Fatalf("method %d: found none", want)
		}
		for s, width := range widths {
			if got := m.StringWidth(s); got != width {
				t.Errorf("method %d: %q is %d cells with the method found, want %d", want, s, got, width)
			}
		}
	}
	if m, ok := FindMethod(map[string]int{"a": 2}); ok {
		t.Errorf("found %d for impossible widths", m)
	}
}
