package kitty

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"runtime"
	"slices"
	"testing"
)

func TestDecodeUntrustedSize(t *testing.T) {
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	// The size is at the start of the header chunk, which is after the signature.
	huge := bytes.Clone(small.Bytes())
	binary.BigEndian.PutUint32(huge[16:], 1<<30)
	binary.BigEndian.PutUint32(huge[20:], 1<<20)
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))

	for name, tt := range map[string]struct {
		decoder Decoder
		data    []byte
		err     error
	}{
		"negative":           {Decoder{Width: -1, Height: 1}, nil, nil},
		"overflow":           {Decoder{Width: math.MaxInt, Height: math.MaxInt}, nil, ErrImageTooLarge},
		"too wide":           {Decoder{Width: 10001, Height: 1}, nil, ErrImageTooLarge},
		"no width, too high": {Decoder{Width: 0, Height: 10001}, nil, ErrImageTooLarge},
		"as wide as allowed": {Decoder{Width: 10000, Height: 1}, make([]byte, 40000), nil},
		"fewer pixels":       {Decoder{Width: 2, Height: 2}, make([]byte, 15), io.EOF},
		"all pixels":         {Decoder{Width: 2, Height: 2}, make([]byte, 16), nil},
		"PNG":                {Decoder{Format: PNG}, small.Bytes(), nil},
		"PNG that is huge":   {Decoder{Format: PNG}, huge, ErrImageTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tt.decoder.Decode(bytes.NewReader(tt.data)); !errors.Is(err, tt.err) {
				t.Fatalf("got error %v, want %v", err, tt.err)
			}
		})
	}
}

func TestDecodeAllocatesForTheData(t *testing.T) {
	allocated := func(d Decoder, data []byte) uint64 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, _ = d.Decode(bytes.NewReader(data))
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	if got := allocated(Decoder{Width: 10000, Height: 10000}, nil); got > 1<<20 {
		t.Errorf("allocated %d bytes for no pixels", got)
	}

	// A chunk before the palette, which the size check must not keep.
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black})); err != nil {
		t.Fatal(err)
	}
	chunk := binary.BigEndian.AppendUint32(nil, 16<<20)
	chunk = append(chunk, "tEXt"...)
	chunk = append(chunk, make([]byte, 16<<20)...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	const headerEnd = 33
	data := slices.Concat(img.Bytes()[:headerEnd], chunk, img.Bytes()[headerEnd:])
	if got := allocated(Decoder{Format: PNG}, data); got > 1<<20 {
		t.Errorf("allocated %d bytes for a PNG with one pixel", got)
	}
}
