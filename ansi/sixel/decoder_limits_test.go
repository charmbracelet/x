package sixel

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestDecodeUntrustedData(t *testing.T) {
	for name, tt := range map[string]struct {
		data string
		size image.Point
		err  error
	}{
		"color out of range":    {"\"1;1;10;6#300~~~~", image.Pt(10, 6), ErrInvalidColor},
		"huge size":             {"\"1;1;9999999999;9999999999~~~~~~~~", image.Point{}, ErrImageTooLarge},
		"huge repeat, no size":  {"#0!99999999999999~-", image.Point{}, ErrImageTooLarge},
		"size that overflows":   {"\"1;1;9223372036854775808;6#0~~~~", image.Point{}, ErrImageTooLarge},
		"repeats that overflow": {"#0" + strings.Repeat("!9223372036854775807~", 3) + "-", image.Point{}, ErrImageTooLarge},
		"wraps to a small size": {"\"1;1;18446744073709551626;6#0~", image.Point{}, ErrImageTooLarge},
		"wraps to a color":      {"\"1;1;10;6#18446744073709551617~", image.Pt(10, 6), ErrInvalidColor},
		"overflow after pixels": {"#0~!9223372036854775807~", image.Point{}, ErrImageTooLarge},
		"too high":              {"\"1;1;1;10001#0~", image.Point{}, ErrImageTooLarge},
		"one row, too wide":     {"#0!10001~", image.Point{}, ErrImageTooLarge},
		"as wide as allowed":    {"#0!10000~", image.Pt(10000, 6), nil},
		"huge repeat":           {"\"1;1;10;6#0!99999999999999~-", image.Pt(10, 6), nil},
		"repeat of no pixel":    {"\"1;1;10;6#0!12-", image.Pt(10, 6), ErrInvalidRepeat},
		"shorter than 16 bytes": {"\"1;1;2;6#0~~-", image.Pt(2, 6), nil},
		"wide image, no size":   {"#0" + strings.Repeat("~", 5000), image.Pt(5000, 6), nil},
		"tall image, no size":   {"#0" + strings.Repeat("~~~~-", 1600), image.Pt(4, 9600), nil},
	} {
		t.Run(name, func(t *testing.T) {
			img, err := (&Decoder{}).Decode(strings.NewReader(tt.data))
			if !errors.Is(err, tt.err) {
				t.Fatalf("got error %v, want %v", err, tt.err)
			}
			var size image.Point
			if img != nil {
				size = img.Bounds().Size()
			}
			if size != tt.size {
				t.Fatalf("got size %v, want %v", size, tt.size)
			}
		})
	}
}

func TestDecodeKeepsPixelsAfterARepeat(t *testing.T) {
	want := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for y := range 6 {
		for x := range 8 {
			if x < 5 || y == 0 {
				want.Set(x, y, color.RGBA{255, 0, 0, 255})
			}
		}
	}
	var data bytes.Buffer
	if err := (&Encoder{}).Encode(&data, want); err != nil {
		t.Fatal(err)
	}
	got, err := (&Decoder{}).Decode(&data)
	if err != nil {
		t.Fatal(err)
	}
	for y := range 6 {
		for x := range 8 {
			if got.At(x, y) != want.At(x, y) {
				t.Errorf("pixel %d,%d is %v, want %v", x, y, got.At(x, y), want.At(x, y))
			}
		}
	}
}
