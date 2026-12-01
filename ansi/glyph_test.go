package ansi

import (
	"encoding/base64"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestRequestGlyphSupport(t *testing.T) {
	if want := "\x1b_25a1;s\x1b\\"; RequestGlyphSupport != want {
		t.Errorf("got %q, want %q", RequestGlyphSupport, want)
	}
}

func TestQueryGlyph(t *testing.T) {
	cases := map[string]struct {
		cp      rune
		want    string
		wantErr bool
	}{
		"nerd font":  {cp: 0xE0A0, want: "\x1b_25a1;q;cp=e0a0\x1b\\"},
		"block":      {cp: 0x100000, want: "\x1b_25a1;q;cp=100000\x1b\\"},
		"ascii":      {cp: 'a', want: "\x1b_25a1;q;cp=61\x1b\\"},
		"surrogate":  {cp: 0xD800, wantErr: true},
		"too large":  {cp: 0x110000, wantErr: true},
		"negative":   {cp: -1, wantErr: true},
		"max scalar": {cp: 0x10FFFF, want: "\x1b_25a1;q;cp=10ffff\x1b\\"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := QueryGlyph(c.cp)
			checkGlyphResult(t, got, err, c.want, c.wantErr)
		})
	}
}

func TestQueryGlyphGrapheme(t *testing.T) {
	cases := map[string]struct {
		cps     []rune
		want    string
		wantErr bool
	}{
		"family": {
			cps:  []rune{0x1F468, 0x200D, 0x1F469, 0x200D, 0x1F467},
			want: "\x1b_25a1;q;grapheme=1f468,200d,1f469,200d,1f467\x1b\\",
		},
		"one":       {cps: []rune{'a'}, want: "\x1b_25a1;q;grapheme=61\x1b\\"},
		"32":        {cps: []rune(strings.Repeat("a", 32)), want: "\x1b_25a1;q;grapheme=" + strings.Repeat("61,", 31) + "61\x1b\\"},
		"empty":     {wantErr: true},
		"33":        {cps: []rune(strings.Repeat("a", 33)), wantErr: true},
		"surrogate": {cps: []rune{'a', 0xDFFF}, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := QueryGlyphGrapheme(c.cps...)
			checkGlyphResult(t, got, err, c.want, c.wantErr)
		})
	}
}

func TestRegisterGlyph(t *testing.T) {
	glyf := []byte{0x00, 0x01, 0x02, 0xff}
	vg := []byte("fill=nonzero,fg:M0 0L10 0L10 10Z")
	cases := map[string]struct {
		cp      rune
		payload []byte
		r       GlyphRegistration
		want    string
		wantErr bool
	}{
		"glyf defaults": {
			cp: 0x100000, payload: glyf, r: GlyphRegistration{Reply: GlyphReplyAll},
			want: "\x1b_25a1;r;cp=100000;AAEC/w==\x1b\\",
		},
		"zero reply": {
			cp: 0x100000, payload: glyf,
			want: "\x1b_25a1;r;cp=100000;reply=0;AAEC/w==\x1b\\",
		},
		"glyf all keys": {
			cp: 0x1003ff, payload: glyf,
			r: GlyphRegistration{
				Format: GlyphFormatGlyf, Reply: GlyphReplyErrors, Width: 2,
				HAlign: "center", VAlign: "baseline",
				UnitsPerEm: 2048, AdvanceWidth: 1200, LineHeight: 2400, YMin: -400,
				Size: "advance", Pad: [4]float64{0.1, 0, 0.25, 0},
			},
			want: "\x1b_25a1;r;cp=1003ff;fmt=glyf;reply=2;width=2;align=center,baseline;upm=2048;aw=1200;lh=2400;ymin=-400;size=advance;pad=0.1,0,0.25,0;AAEC/w==\x1b\\",
		},
		"colrv1": {
			cp: 0x100001, payload: glyf, r: GlyphRegistration{Format: GlyphFormatColrV1, Reply: GlyphReplyAll},
			want: "\x1b_25a1;r;cp=100001;fmt=colrv1;AAEC/w==\x1b\\",
		},
		"one align defaults the other": {
			cp: 0x100000, payload: glyf, r: GlyphRegistration{Reply: GlyphReplyAll, VAlign: "end"},
			want: "\x1b_25a1;r;cp=100000;align=center,end;AAEC/w==\x1b\\",
		},
		"vg": {
			cp: 0x100000, payload: vg,
			r: GlyphRegistration{
				Format: GlyphFormatVG, Reply: GlyphReplyErrors, Width: 1,
				ViewBox: [4]float64{0, 0, 24, 24}, Fit: "cover", HAlign: "start", VAlign: "end",
			},
			want: "\x1b_25a1;r;cp=100000;fmt=vg;reply=2;width=1;align=start,end;vb=0,0,24,24;fit=cover;fill=nonzero,fg:M0 0L10 0L10 10Z\x1b\\",
		},
		"vg ignores font keys": {
			cp: 0x100000, payload: vg,
			r: GlyphRegistration{
				Format: GlyphFormatVG, Reply: GlyphReplyAll, ViewBox: [4]float64{-1.5, 0, 24, 12},
				UnitsPerEm: 1000, Size: "height", Pad: [4]float64{0.5},
			},
			want: "\x1b_25a1;r;cp=100000;fmt=vg;vb=-1.5,0,24,12;fill=nonzero,fg:M0 0L10 0L10 10Z\x1b\\",
		},
		"max glyf payload": {
			cp: 0x100000, payload: make([]byte, 32*1024), r: GlyphRegistration{Reply: GlyphReplyAll},
			want: "\x1b_25a1;r;cp=100000;" + base64.StdEncoding.EncodeToString(make([]byte, 32*1024)) + "\x1b\\",
		},

		"below block":         {cp: 0xFFFFF, payload: glyf, wantErr: true},
		"above block":         {cp: 0x100400, payload: glyf, wantErr: true},
		"nerd font codepoint": {cp: 0xE0A0, payload: glyf, wantErr: true},
		"empty payload":       {cp: 0x100000, wantErr: true},
		"glyf too large":      {cp: 0x100000, payload: make([]byte, 32*1024+1), wantErr: true},
		"bad reply":           {cp: 0x100000, payload: glyf, r: GlyphRegistration{Reply: 3}, wantErr: true},
		"bad width":           {cp: 0x100000, payload: glyf, r: GlyphRegistration{Width: 3}, wantErr: true},
		"bad halign":          {cp: 0x100000, payload: glyf, r: GlyphRegistration{HAlign: "left"}, wantErr: true},
		"halign baseline":     {cp: 0x100000, payload: glyf, r: GlyphRegistration{HAlign: "baseline"}, wantErr: true},
		"bad size":            {cp: 0x100000, payload: glyf, r: GlyphRegistration{Size: "fill"}, wantErr: true},
		"negative upm":        {cp: 0x100000, payload: glyf, r: GlyphRegistration{UnitsPerEm: -1}, wantErr: true},
		"negative aw":         {cp: 0x100000, payload: glyf, r: GlyphRegistration{AdvanceWidth: -1}, wantErr: true},
		"pad above one":       {cp: 0x100000, payload: glyf, r: GlyphRegistration{Pad: [4]float64{0, 1.5}}, wantErr: true},
		"pad negative":        {cp: 0x100000, payload: glyf, r: GlyphRegistration{Pad: [4]float64{-0.1}}, wantErr: true},
		"pad NaN":             {cp: 0x100000, payload: glyf, r: GlyphRegistration{Pad: [4]float64{math.NaN()}}, wantErr: true},
		"vg no viewBox":       {cp: 0x100000, payload: vg, r: GlyphRegistration{Format: GlyphFormatVG}, wantErr: true},
		"vg thin viewBox": {
			cp: 0x100000, payload: vg,
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 4097, 1}},
			wantErr: true,
		},
		"vg huge viewBox": {
			cp: 0x100000, payload: vg,
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{2e6, 0, 24, 24}},
			wantErr: true,
		},
		"vg NaN viewBox": {
			cp: 0x100000, payload: vg,
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, math.NaN(), 24}},
			wantErr: true,
		},
		"vg bad fit": {
			cp: 0x100000, payload: vg,
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}, Fit: "advance"},
			wantErr: true,
		},
		"vg baseline": {
			cp: 0x100000, payload: vg,
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}, VAlign: "baseline"},
			wantErr: true,
		},
		"vg semicolon": {
			cp: 0x100000, payload: []byte("fill=nonzero,fg:M0 0;L1 1"),
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}},
			wantErr: true,
		},
		"vg control": {
			cp: 0x100000, payload: []byte("fill=nonzero,fg:M0 0\nL1 1"),
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}},
			wantErr: true,
		},
		"vg non-ascii": {
			cp: 0x100000, payload: []byte("fill=nonzero,fg:M0 0L1 1é"),
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}},
			wantErr: true,
		},
		"vg too large": {
			cp: 0x100000, payload: []byte("fill=nonzero,fg:M0 0" + strings.Repeat("L1 1", 8*1024)),
			r:       GlyphRegistration{Format: GlyphFormatVG, ViewBox: [4]float64{0, 0, 24, 24}},
			wantErr: true,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := RegisterGlyph(c.cp, c.payload, c.r)
			checkGlyphResult(t, got, err, c.want, c.wantErr)
		})
	}
}

func TestClearGlyph(t *testing.T) {
	cases := map[string]struct {
		cp      rune
		reply   GlyphReply
		want    string
		wantErr bool
	}{
		"default reply": {cp: 0x100000, reply: GlyphReplyAll, want: "\x1b_25a1;c;cp=100000\x1b\\"},
		"no reply":      {cp: 0x1003ff, reply: GlyphReplyNone, want: "\x1b_25a1;c;cp=1003ff;reply=0\x1b\\"},
		"errors only":   {cp: 0x100010, reply: GlyphReplyErrors, want: "\x1b_25a1;c;cp=100010;reply=2\x1b\\"},
		"out of block":  {cp: 0xF0000, reply: GlyphReplyAll, wantErr: true},
		"bad reply":     {cp: 0x100000, reply: -1, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ClearGlyph(c.cp, c.reply)
			checkGlyphResult(t, got, err, c.want, c.wantErr)
		})
	}
}

func TestClearAllGlyphs(t *testing.T) {
	cases := map[string]struct {
		reply   GlyphReply
		want    string
		wantErr bool
	}{
		"default reply": {reply: GlyphReplyAll, want: "\x1b_25a1;c\x1b\\"},
		"no reply":      {reply: GlyphReplyNone, want: "\x1b_25a1;c;reply=0\x1b\\"},
		"errors only":   {reply: GlyphReplyErrors, want: "\x1b_25a1;c;reply=2\x1b\\"},
		"bad reply":     {reply: 7, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ClearAllGlyphs(c.reply)
			checkGlyphResult(t, got, err, c.want, c.wantErr)
		})
	}
}

func checkGlyphResult(t *testing.T, got string, err error, want string, wantErr bool) {
	t.Helper()
	if wantErr {
		if err == nil {
			t.Fatalf("expected an error, got %q", got)
		}
		if got != "" {
			t.Errorf("expected no sequence with an error, got %q", got)
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParseGlyphResponse(t *testing.T) {
	cases := map[string]struct {
		in   string
		want GlyphResponse
		ok   bool
	}{
		"support": {
			in:   "\x1b_25a1;s;fmt=vg,glyf,colrv0,colrv1\x1b\\",
			want: GlyphResponse{Verb: 's', Formats: []string{"vg", "glyf", "colrv0", "colrv1"}},
			ok:   true,
		},
		"support glyf only": {
			in:   "\x1b_25a1;s;fmt=glyf\x1b\\",
			want: GlyphResponse{Verb: 's', Formats: []string{"glyf"}},
			ok:   true,
		},
		"support with caps": {
			in:   "\x1b_25a1;s;fmt=vg,glyf;cap=grapheme\x1b\\",
			want: GlyphResponse{Verb: 's', Formats: []string{"vg", "glyf"}, Caps: []string{"grapheme"}},
			ok:   true,
		},
		"support empty fmt and cap": {
			in:   "\x1b_25a1;s;fmt=;cap=\x1b\\",
			want: GlyphResponse{Verb: 's'},
			ok:   true,
		},
		"support unknown names and fields": {
			in:   "\x1b_25a1;s;fmt=glyf,svg9;future=1;cap=grapheme,ligatures\x1b\\",
			want: GlyphResponse{Verb: 's', Formats: []string{"glyf", "svg9"}, Caps: []string{"grapheme", "ligatures"}},
			ok:   true,
		},
		"8-bit framing": {
			in:   "\x9f25a1;s;fmt=glyf\x9c",
			want: GlyphResponse{Verb: 's', Formats: []string{"glyf"}},
			ok:   true,
		},
		"query empty status": {
			in:   "\x1b_25a1;q;cp=e0a0;status=\x1b\\",
			want: GlyphResponse{Verb: 'q', Codepoint: 0xE0A0},
			ok:   true,
		},
		"query system": {
			in:   "\x1b_25a1;q;cp=e0a0;status=system\x1b\\",
			want: GlyphResponse{Verb: 'q', Codepoint: 0xE0A0, Status: "system"},
			ok:   true,
		},
		"query glossary": {
			in:   "\x1b_25a1;q;cp=100000;status=glossary\x1b\\",
			want: GlyphResponse{Verb: 'q', Codepoint: 0x100000, Status: "glossary"},
			ok:   true,
		},
		"query system and glossary": {
			in:   "\x1b_25a1;q;cp=100000;status=system,glossary\x1b\\",
			want: GlyphResponse{Verb: 'q', Codepoint: 0x100000, Status: "system,glossary"},
			ok:   true,
		},
		"query grapheme": {
			in: "\x1b_25a1;q;grapheme=1f468,200d,1f469,200d,1f467;status=system\x1b\\",
			want: GlyphResponse{
				Verb: 'q', Grapheme: []rune{0x1F468, 0x200D, 0x1F469, 0x200D, 0x1F467}, Status: "system",
			},
			ok: true,
		},
		"query unsupported": {
			in:   "\x1b_25a1;q;grapheme=1f468,200d,1f469;reason=unsupported\x1b\\",
			want: GlyphResponse{Verb: 'q', Grapheme: []rune{0x1F468, 0x200D, 0x1F469}, Reason: "unsupported"},
			ok:   true,
		},
		"query malformed": {
			in:   "\x1b_25a1;q;reason=malformed_query\x1b\\",
			want: GlyphResponse{Verb: 'q', Reason: "malformed_query"},
			ok:   true,
		},
		"query unknown": {
			in:   "\x1b_25a1;q;cp=1f600;reason=unknown\x1b\\",
			want: GlyphResponse{Verb: 'q', Codepoint: 0x1F600, Reason: "unknown"},
			ok:   true,
		},
		"register success": {
			in:   "\x1b_25a1;r;cp=100000;status=0\x1b\\",
			want: GlyphResponse{Verb: 'r', Codepoint: 0x100000, Status: "0"},
			ok:   true,
		},
		"clear success": {
			in:   "\x1b_25a1;c;cp=100000;status=0\x1b\\",
			want: GlyphResponse{Verb: 'c', Codepoint: 0x100000, Status: "0"},
			ok:   true,
		},
		"clear all success": {
			in:   "\x1b_25a1;c;status=0\x1b\\",
			want: GlyphResponse{Verb: 'c', Status: "0"},
			ok:   true,
		},
		"clear out of namespace": {
			in:   "\x1b_25a1;c;cp=e0a0;status=1;reason=out_of_namespace\x1b\\",
			want: GlyphResponse{Verb: 'c', Codepoint: 0xE0A0, Status: "1", Reason: "out_of_namespace"},
			ok:   true,
		},
		"unknown field": {
			in:   "\x1b_25a1;r;cp=100000;extra=yes;status=0;flag\x1b\\",
			want: GlyphResponse{Verb: 'r', Codepoint: 0x100000, Status: "0"},
			ok:   true,
		},

		"not glyph":       {in: "\x1b_Gi=1;OK\x1b\\"},
		"identifier only": {in: "\x1b_25a1\x1b\\"},
		"no semicolon":    {in: "\x1b_25a1s\x1b\\"},
		"unknown verb":    {in: "\x1b_25a1;x;status=0\x1b\\"},
		"long verb":       {in: "\x1b_25a1;sq\x1b\\"},
		"empty verb":      {in: "\x1b_25a1;\x1b\\"},
		"no terminator":   {in: "\x1b_25a1;s;fmt=glyf"},
		"no introducer":   {in: "25a1;s;fmt=glyf\x1b\\"},
		"bad cp":          {in: "\x1b_25a1;r;cp=zz;status=0\x1b\\"},
		"bad grapheme":    {in: "\x1b_25a1;q;grapheme=61,,62;status=\x1b\\"},
		"surrogate cp":    {in: "\x1b_25a1;q;cp=d800;status=\x1b\\"},
		"empty":           {in: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := ParseGlyphResponse(c.in)
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v", ok, c.ok)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestGlyphResponseHelpers(t *testing.T) {
	cases := map[string]struct {
		in       string
		success  bool
		coverage []string
	}{
		"register success":    {in: "\x1b_25a1;r;cp=100000;status=0\x1b\\", success: true, coverage: []string{"0"}},
		"register error":      {in: "\x1b_25a1;r;cp=100000;status=1;reason=malformed_payload\x1b\\", coverage: []string{"1"}},
		"query empty":         {in: "\x1b_25a1;q;cp=100000;status=\x1b\\"},
		"query both":          {in: "\x1b_25a1;q;cp=100000;status=system,glossary\x1b\\", coverage: []string{"system", "glossary"}},
		"query reason":        {in: "\x1b_25a1;q;cp=100000;reason=unknown\x1b\\"},
		"zero status reasons": {in: "\x1b_25a1;r;cp=100000;status=0;reason=no_space\x1b\\", coverage: []string{"0"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, ok := ParseGlyphResponse(c.in)
			if !ok {
				t.Fatal("not parsed")
			}
			if r.Success() != c.success {
				t.Errorf("Success() = %v, want %v", r.Success(), c.success)
			}
			if !reflect.DeepEqual(r.Coverage(), c.coverage) {
				t.Errorf("Coverage() = %v, want %v", r.Coverage(), c.coverage)
			}
		})
	}
}
