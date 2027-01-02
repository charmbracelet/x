package ansi

import (
	"strings"
	"unicode"
)

// widthRules describes how a terminal measures a cluster, which is a character
// made of several others. Terminals mix these rules freely. The zero value adds
// up everything.
type widthRules struct {
	// joiner is what a zero width joiner does.
	joiner joinerRule
	// limit is how wide a cluster can get.
	limit limitRule
	// skinTones is whether a skin tone takes no room of its own.
	skinTones bool
	// wideEmoji is whether an emoji selector makes a character two cells wide.
	wideEmoji bool
	// wideHands is whether the few emoji that take a skin tone, but are one cell
	// wide, such as ✌, are two cells instead. Without skinTones, those in
	// tmuxJoined still take one without more room. Only tmux does this.
	wideHands bool
	// marks is which accents and vowel signs take room.
	marks markRule
}

// joinerRule is what a zero width joiner does to a cluster.
type joinerRule uint8

const (
	joinerIgnored joinerRule = iota // both sides count
	joinerHides                     // what follows takes no room
	joinerCounts                    // both sides count, and so do all invisible characters
	joinerRules
)

// limitRule is how wide a cluster can get.
type limitRule uint8

const (
	limitNone   limitRule = iota // as wide as its characters
	limitTwo                     // two cells
	limitWide                    // two cells, if it has a character that wide
	limitWidest                  // its widest character
	limitMarks                   // two cells: its widest character, and vowel signs
)

// markRule is which accents and vowel signs take room.
type markRule uint8

const (
	marksSpacing markRule = iota // those that are drawn next to the character
	marksNone
	marksAll // each of them, like any other character
)

// firstRules is the first of the methods that stand for [widthRules], see
// [Method.rules].
const firstRules = GraphemeWidth + 1

// ruleMethods is how many combinations of rules there are.
const ruleMethods = Method(joinerRules) * Method(len(sizeRules)) * 8

// sizeRules are the limits and marks that go together, as not every combination
// fits in a [Method], or exists.
var sizeRules = [...]struct {
	limit limitRule
	marks markRule
}{
	{limitNone, marksSpacing},
	{limitNone, marksNone},
	{limitNone, marksAll},
	{limitTwo, marksSpacing},
	{limitTwo, marksNone},
	{limitWide, marksSpacing},
	{limitWide, marksNone},
	{limitWidest, marksSpacing},
	{limitWidest, marksNone},
	{limitMarks, marksSpacing},
}

// rules returns the rules that m, one of the methods from firstRules on, stands
// for.
func (m Method) rules() widthRules {
	n := m - firstRules
	size := sizeRules[n/8%Method(len(sizeRules))]
	return widthRules{
		wideHands: n&1 != 0,
		wideEmoji: n&2 != 0,
		skinTones: n&4 != 0,
		limit:     size.limit,
		marks:     size.marks,
		joiner:    joinerRule(n / 8 / Method(len(sizeRules)) % Method(joinerRules)),
	}
}

// FindMethod returns the method that gives each text its width, and false if
// none does. Use it with texts measured in a terminal to measure others like that
// terminal. Terminals differ in joined emoji, emoji selectors, skin tones, and
// Indic conjuncts and vowel signs, so the texts should have some of each.
//
// The methods it returns beyond [WcWidth] and [GraphemeWidth] have no fixed
// value, so don't store them.
func FindMethod(widths map[string]int) (Method, bool) {
	fits := func(m Method) bool {
		for text, width := range widths {
			if m.StringWidth(text) != width {
				return false
			}
		}
		return true
	}
	for _, m := range []Method{WcWidth, GraphemeWidth} {
		if fits(m) {
			return m, true
		}
	}
	for m := firstRules; m < firstRules+ruleMethods; m++ {
		if fits(m) {
			return m, true
		}
	}
	return 0, false
}

// tmuxJoined are the emoji that tmux joins with a skin tone, from its
// utf8_should_combine.
const tmuxJoined = "👋👌👍👎👏👐👦👧👨👩👮👰👱👲👳👴👵👶👷👸👼💁💂💃💅💆💇💪🕵🕺🖐🖕🖖🙅🙆🙇🙋🙌🙍🙎🙏🚴🚵🚶🤦🤷🤸🤹🤽🤾🦵🦶🦸🦹🧍🧎🧏🧑🧒🧓🧔🧕🧖🧗🧘🧙🧚🧛🧜🧝🧞🧟"

// handEmoji are the emoji that [widthRules.wideHands] is about.
const handEmoji = "☝⛹✌✍🏋🏌🕴🕵🖐"

const (
	zwj           = '\u200d'
	emojiSelector = '\ufe0f'
)

func (r widthRules) clusterWidth(cluster string) int {
	var width, widest, marks, last int
	var first rune
	for i, c := range cluster {
		if i == 0 {
			first = c
		}
		var w int
		switch {
		case c < 0x300: //nolint:mnd // nothing below is special
			w = wcRuneWidth(c)
		case c == zwj && r.joiner == joinerHides:
			return r.limited(cluster, width, widest, marks)
		case r.joiner == joinerCounts && unicode.In(c, unicode.Cf, unicode.Me):
			w = 1
		case c == emojiSelector:
			if r.wideEmoji && last == 1 {
				width++
				widest = 2
			}
		case c >= 0x1f1e6 && c <= 0x1f1ff:
			w = 1
			if last == 1 {
				widest = 2 // the second half of a flag
			}
		case c >= 0x1f3fb && c <= 0x1f3ff && last > 0 &&
			(r.skinTones || r.wideHands && strings.ContainsRune(tmuxJoined, first)):
		case unicode.Is(unicode.Mc, c):
			if r.marks != marksNone {
				w = wcRuneWidth(c)
				marks += w
			}
		case r.marks == marksAll && unicode.Is(unicode.Mn, c):
			w = 1
		case r.wideHands && strings.ContainsRune(handEmoji, c):
			w = 2
		default:
			w = wcRuneWidth(c)
		}
		width += w
		widest = max(widest, w)
		if w > 0 {
			last = w
		}
	}
	return r.limited(cluster, width, widest, marks)
}

func (r widthRules) limited(cluster string, width, widest, marks int) int {
	switch {
	case r.limit == limitTwo, r.limit == limitWide && widest == 2:
		return min(2, width)
	case r.limit == limitMarks:
		return min(2, width, widest+marks)
	case r.limit == limitWidest:
		return graphemeWidth(cluster, widest)
	}
	return width
}
