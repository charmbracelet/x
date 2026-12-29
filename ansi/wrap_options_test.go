package ansi

import "testing"

// A line does not break between the hyphens of an option and its name.
func TestWrapOptions(t *testing.T) {
	for name, tt := range map[string]struct {
		in          string
		limit       int
		breakpoints string
		want        string
	}{
		"option":                     {"use --long-option", 8, "", "use\n--long-\noption"},
		"in parentheses":             {"foo (--opt)", 7, "", "foo\n(--opt)"},
		"in brackets":                {"run [-v]", 6, "", "run\n[-v]"},
		"in quotes":                  {`use "--opt"`, 7, "", "use\n\"--opt\""},
		"after a no-break space":     {"foo \u00a0--bar", 7, "", "foo\n\u00a0--bar"},
		"after a breakpoint":         {"foo -v,--verbose", 9, ",", "foo -v,\n--verbose"},
		"after a wide breakpoint":    {"foo a。--bar", 9, "。", "foo a。\n--bar"},
		"hyphen as a breakpoint too": {"foo --bar", 6, "-", "foo\n--bar"},
		"after a wide space":         {"foo\u3000--bar", 7, "", "foo\n--bar"},
		"style between the hyphens":  {"foo -\x1b[1m-\x1b[mbar", 6, "", "foo\n-\x1b[1m-\x1b[mbar"},
		"list marker":                {"- item", 6, "", "- item"},
		"hyphen in a word":           {"a well-known", 8, "", "a well-\nknown"},
		"hyphen after wide letters":  {"foo 日本-bar", 9, "", "foo 日本-\nbar"},
		"hyphen after a fraction":    {"a ½-inch", 4, "", "a ½-\ninch"},
		"hyphen after a digit":       {"foo 12-bar", 8, "", "foo 12-\nbar"},
	} {
		t.Run(name, func(t *testing.T) {
			for fn, wrap := range map[string]func(string, int, string) string{
				"Wrap": Wrap, "WrapWc": WrapWc, "Wordwrap": Wordwrap, "WordwrapWc": WordwrapWc,
			} {
				if got := wrap(tt.in, tt.limit, tt.breakpoints); got != tt.want {
					t.Errorf("%s: got %q, want %q", fn, got, tt.want)
				}
			}
		})
	}
}
