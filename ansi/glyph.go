package ansi

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Glyph Protocol registration block. Registrations and clears are only
// accepted for codepoints in this block.
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
const (
	GlyphBlockStart rune = 0x100000
	GlyphBlockEnd   rune = 0x1003FF
)

// GlyphReply is the reply level of a Glyph Protocol register or clear.
type GlyphReply int

// Glyph Protocol reply levels.
const (
	// GlyphReplyNone asks the terminal not to reply at all.
	GlyphReplyNone GlyphReply = iota
	// GlyphReplyAll asks the terminal to reply on success and failure. This
	// is the terminal's default.
	GlyphReplyAll
	// GlyphReplyErrors asks the terminal to reply on failure only.
	GlyphReplyErrors
)

// GlyphFormat is a Glyph Protocol payload format.
type GlyphFormat string

// Glyph Protocol payload formats.
const (
	GlyphFormatVG     GlyphFormat = "vg"
	GlyphFormatGlyf   GlyphFormat = "glyf"
	GlyphFormatColrV0 GlyphFormat = "colrv0"
	GlyphFormatColrV1 GlyphFormat = "colrv1"
)

// glyphMaxPayload is the largest payload a terminal accepts: decoded for the
// binary formats, as sent for vg.
const glyphMaxPayload = 32 * 1024

// glyphMaxGrapheme is the most codepoints a grapheme query can carry.
const glyphMaxGrapheme = 32

// RequestGlyphSupport is a sequence that asks the terminal which Glyph
// Protocol payload formats and capabilities it supports. Send it before
// [RequestPrimaryDeviceAttributes]: if the DA1 reply arrives with no Glyph
// Protocol reply before it, the terminal doesn't support the protocol.
//
//	APC 25a1 ; s ST
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
const RequestGlyphSupport = "\x1b_25a1;s\x1b\\"

// QueryGlyph returns a sequence that asks the terminal which sources can
// render the codepoint cp.
//
//	APC 25a1 ; q ; cp=<hex> ST
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func QueryGlyph(cp rune) (string, error) {
	if !utf8.ValidRune(cp) {
		return "", fmt.Errorf("glyph: invalid codepoint %#x", cp)
	}
	return glyphSequence("q", "cp="+glyphHex(cp)), nil
}

// QueryGlyphGrapheme returns a sequence that asks the terminal whether it
// renders the grapheme cluster made of cps, 1 to 32 codepoints. Only send it
// when the terminal lists the grapheme capability.
//
//	APC 25a1 ; q ; grapheme=<hex>,<hex>,... ST
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func QueryGlyphGrapheme(cps ...rune) (string, error) {
	if len(cps) == 0 || len(cps) > glyphMaxGrapheme {
		return "", fmt.Errorf("glyph: grapheme must have 1 to %d codepoints, got %d", glyphMaxGrapheme, len(cps))
	}
	hexes := make([]string, len(cps))
	for i, cp := range cps {
		if !utf8.ValidRune(cp) {
			return "", fmt.Errorf("glyph: invalid codepoint %#x", cp)
		}
		hexes[i] = glyphHex(cp)
	}
	return glyphSequence("q", "grapheme="+strings.Join(hexes, ",")), nil
}

// GlyphRegistration holds the options of a Glyph Protocol registration. Zero
// values are left out of the sequence, so the terminal uses its defaults.
type GlyphRegistration struct {
	// Format is the payload format. Empty means glyf.
	Format GlyphFormat
	// Reply is the reply level. The zero value is [GlyphReplyNone].
	Reply GlyphReply
	// Width is the number of cells the glyph is drawn across, 1 or 2.
	Width int
	// HAlign and VAlign place the glyph in its cells: start, center or end,
	// and baseline vertically for the font formats. Setting one defaults the
	// other to center.
	HAlign, VAlign string

	// ViewBox is the vg viewBox: x, y, width and height. Required for vg.
	ViewBox [4]float64
	// Fit is the vg scale mode: contain, cover or stretch.
	Fit string

	// UnitsPerEm is the font formats' coordinate space (upm).
	UnitsPerEm int
	// AdvanceWidth, LineHeight and YMin are the font formats' authored extent
	// (aw, lh, ymin) in upm units. Setting any of them declares the extent.
	AdvanceWidth, LineHeight, YMin int
	// Size is the font formats' scale mode: height, advance, contain, cover
	// or stretch.
	Size string
	// Pad holds the font formats' top, right, bottom and left insets, each a
	// fraction from 0 to 1.
	Pad [4]float64
}

// RegisterGlyph returns a sequence that registers a glyph for cp, which must
// be in the registration block. The vg payload is its text; every other
// format's payload is its binary form, which RegisterGlyph encodes as base64.
// Only send it to a terminal that answered [RequestGlyphSupport], with a
// format it listed.
//
//	APC 25a1 ; r ; cp=<hex> [ ; key=value ]* ; <payload> ST
//
// It returns an error for a registration the terminal would reject because
// of its keys or the size of its payload. It doesn't parse the payload.
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func RegisterGlyph(cp rune, payload []byte, r GlyphRegistration) (string, error) {
	if err := checkGlyphBlock(cp); err != nil {
		return "", err
	}
	fields := []string{"r", "cp=" + glyphHex(cp)}
	if r.Format != "" {
		fields = append(fields, "fmt="+string(r.Format))
	}
	if r.Reply != GlyphReplyAll {
		reply, err := glyphReply(r.Reply)
		if err != nil {
			return "", err
		}
		fields = append(fields, reply)
	}
	switch r.Width {
	case 0:
	case 1, 2:
		fields = append(fields, "width="+strconv.Itoa(r.Width))
	default:
		return "", fmt.Errorf("glyph: width must be 1 or 2, got %d", r.Width)
	}

	vg := r.Format == GlyphFormatVG
	if r.HAlign != "" || r.VAlign != "" {
		h, v := cmp.Or(r.HAlign, "center"), cmp.Or(r.VAlign, "center")
		valid := []string{"start", "center", "end"}
		if !slices.Contains(valid, h) || (!slices.Contains(valid, v) && (vg || v != "baseline")) {
			return "", fmt.Errorf("glyph: invalid align %q,%q", h, v)
		}
		fields = append(fields, "align="+h+","+v)
	}

	var err error
	if vg {
		fields, err = r.vgFields(fields, payload)
	} else {
		fields, err = r.fontFields(fields, payload)
	}
	if err != nil {
		return "", err
	}
	return glyphSequence(fields...), nil
}

// vgFields appends the vg keys and payload to fields.
func (r GlyphRegistration) vgFields(fields []string, payload []byte) ([]string, error) {
	x, y, w, h := r.ViewBox[0], r.ViewBox[1], r.ViewBox[2], r.ViewBox[3]
	if !(w > 0 && h > 0 && w <= 4096*h && h <= 4096*w && w <= 1e6 && h <= 1e6 &&
		math.Abs(x) <= 1e6 && math.Abs(y) <= 1e6) {
		return nil, fmt.Errorf("glyph: invalid vg viewBox %v", r.ViewBox)
	}
	fields = append(fields, "vb="+glyphFloats(r.ViewBox[:]))
	if r.Fit != "" {
		if !slices.Contains([]string{"contain", "cover", "stretch"}, r.Fit) {
			return nil, fmt.Errorf("glyph: invalid vg fit %q", r.Fit)
		}
		fields = append(fields, "fit="+r.Fit)
	}
	if len(payload) == 0 {
		return nil, errors.New("glyph: empty payload")
	}
	if len(payload) > glyphMaxPayload {
		return nil, fmt.Errorf("glyph: vg payload is %d bytes, more than %d", len(payload), glyphMaxPayload)
	}
	for _, c := range payload {
		if c < 0x20 || c > 0x7e || c == ';' {
			return nil, errors.New("glyph: vg payload must be printable ASCII without ';'")
		}
	}
	return append(fields, string(payload)), nil
}

// fontFields appends the font format keys and the base64 payload to fields.
func (r GlyphRegistration) fontFields(fields []string, payload []byte) ([]string, error) {
	for _, kv := range []struct {
		key string
		val int
		pos bool
	}{
		{"upm", r.UnitsPerEm, true},
		{"aw", r.AdvanceWidth, true},
		{"lh", r.LineHeight, true},
		{"ymin", r.YMin, false},
	} {
		if kv.val == 0 {
			continue
		}
		if kv.pos && kv.val < 0 {
			return nil, fmt.Errorf("glyph: %s must be positive, got %d", kv.key, kv.val)
		}
		fields = append(fields, kv.key+"="+strconv.Itoa(kv.val))
	}
	if r.Size != "" {
		if !slices.Contains([]string{"height", "advance", "contain", "cover", "stretch"}, r.Size) {
			return nil, fmt.Errorf("glyph: invalid size %q", r.Size)
		}
		fields = append(fields, "size="+r.Size)
	}
	if r.Pad != [4]float64{} {
		for _, p := range r.Pad {
			if !(p >= 0 && p <= 1) {
				return nil, fmt.Errorf("glyph: pad must be fractions from 0 to 1, got %v", r.Pad)
			}
		}
		fields = append(fields, "pad="+glyphFloats(r.Pad[:]))
	}
	if len(payload) == 0 {
		return nil, errors.New("glyph: empty payload")
	}
	if len(payload) > glyphMaxPayload {
		return nil, fmt.Errorf("glyph: payload is %d bytes, more than %d", len(payload), glyphMaxPayload)
	}
	return append(fields, base64.StdEncoding.EncodeToString(payload)), nil
}

// ClearGlyph returns a sequence that clears the registration of cp, which
// must be in the registration block.
//
//	APC 25a1 ; c ; cp=<hex> [ ; reply=<0|1|2> ] ST
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func ClearGlyph(cp rune, reply GlyphReply) (string, error) {
	if err := checkGlyphBlock(cp); err != nil {
		return "", err
	}
	return clearGlyphs(reply, "cp="+glyphHex(cp))
}

// ClearAllGlyphs returns a sequence that clears every registration in the
// terminal session. Use [GlyphReplyNone] when sending it on exit, so no reply
// arrives after the program stopped reading input.
//
//	APC 25a1 ; c [ ; reply=<0|1|2> ] ST
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func ClearAllGlyphs(reply GlyphReply) (string, error) {
	return clearGlyphs(reply)
}

func clearGlyphs(reply GlyphReply, fields ...string) (string, error) {
	fields = append([]string{"c"}, fields...)
	if reply != GlyphReplyAll {
		r, err := glyphReply(reply)
		if err != nil {
			return "", err
		}
		fields = append(fields, r)
	}
	return glyphSequence(fields...), nil
}

// GlyphResponse is a reply to a Glyph Protocol request.
type GlyphResponse struct {
	// Verb is the request the reply answers: 's', 'q', 'r' or 'c'.
	Verb byte
	// Codepoint is the cp the reply echoes, or 0.
	Codepoint rune
	// Grapheme is the grapheme cluster a grapheme query reply echoes.
	Grapheme []rune
	// Status is the raw status: "0" for a successful register or clear, a
	// nonzero code for a failed one, and for a query the comma-separated
	// sources that render the codepoint, empty for none. It is empty when the
	// reply has a Reason.
	Status string
	// Reason is the error code of a failed request.
	Reason string
	// Formats are the payload formats an 's' reply lists.
	Formats []string
	// Caps are the optional capabilities an 's' reply lists.
	Caps []string
}

// Success reports whether a register or clear succeeded.
func (r GlyphResponse) Success() bool {
	return r.Status == "0" && r.Reason == ""
}

// Coverage returns the sources that render a queried codepoint or grapheme:
// system, glossary, or both. It is empty when nothing renders it.
func (r GlyphResponse) Coverage() []string {
	return glyphList(r.Status)
}

// ParseGlyphResponse parses a Glyph Protocol reply from the raw APC sequence
// apc, framed by ESC _ or the 8-bit APC and terminated by ESC \ or the 8-bit
// ST. It returns false if apc isn't a Glyph Protocol reply. Unknown fields
// are ignored.
//
// See: https://github.com/raphamorim/rio/blob/main/specs/glyph-protocol.md
func ParseGlyphResponse(apc string) (GlyphResponse, bool) {
	var ok bool
	if apc, ok = strings.CutPrefix(apc, "\x1b_"); !ok {
		if apc, ok = strings.CutPrefix(apc, "\x9f"); !ok {
			return GlyphResponse{}, false
		}
	}
	if apc, ok = strings.CutSuffix(apc, "\x1b\\"); !ok {
		if apc, ok = strings.CutSuffix(apc, "\x9c"); !ok {
			return GlyphResponse{}, false
		}
	}
	apc, ok = strings.CutPrefix(apc, "25a1;")
	if !ok {
		return GlyphResponse{}, false
	}

	fields := strings.Split(apc, ";")
	if len(fields[0]) != 1 || !strings.Contains("sqrc", fields[0]) {
		return GlyphResponse{}, false
	}
	res := GlyphResponse{Verb: fields[0][0]}
	for _, f := range fields[1:] {
		key, val, _ := strings.Cut(f, "=")
		switch key {
		case "cp":
			cp, ok := parseGlyphHex(val)
			if !ok {
				return GlyphResponse{}, false
			}
			res.Codepoint = cp
		case "grapheme":
			for _, h := range glyphList(val) {
				cp, ok := parseGlyphHex(h)
				if !ok {
					return GlyphResponse{}, false
				}
				res.Grapheme = append(res.Grapheme, cp)
			}
		case "status":
			res.Status = val
		case "reason":
			res.Reason = val
		case "fmt":
			res.Formats = glyphList(val)
		case "cap":
			res.Caps = glyphList(val)
		}
	}
	return res, true
}

func glyphSequence(fields ...string) string {
	return "\x1b_25a1;" + strings.Join(fields, ";") + "\x1b\\"
}

func checkGlyphBlock(cp rune) error {
	if cp < GlyphBlockStart || cp > GlyphBlockEnd {
		return fmt.Errorf("glyph: codepoint %#x is outside the registration block", cp)
	}
	return nil
}

func glyphReply(r GlyphReply) (string, error) {
	if r < GlyphReplyNone || r > GlyphReplyErrors {
		return "", fmt.Errorf("glyph: invalid reply level %d", r)
	}
	return "reply=" + strconv.Itoa(int(r)), nil
}

func glyphHex(cp rune) string {
	return strconv.FormatInt(int64(cp), 16)
}

// parseGlyphHex parses a hex codepoint, which must be a Unicode scalar value.
func parseGlyphHex(s string) (rune, bool) {
	cp, err := strconv.ParseInt(s, 16, 32)
	if err != nil || !utf8.ValidRune(rune(cp)) {
		return 0, false
	}
	return rune(cp), true
}

func glyphFloats(fs []float64) string {
	s := make([]string, len(fs))
	for i, f := range fs {
		s[i] = strconv.FormatFloat(f, 'f', -1, 64)
	}
	return strings.Join(s, ",")
}

func glyphList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
