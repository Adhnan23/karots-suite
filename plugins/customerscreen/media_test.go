package customerscreen

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"
	"time"
)

// A picture that says it is 20,000 × 20,000 is refused from its header, before anything is decoded (a small file
// could otherwise take gigabytes of a 2 GB shop PC's memory).
func TestAHugePictureIsRefusedBeforeDecoding(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1))) //nolint:errcheck
	raw := b.Bytes()
	// IHDR follows the 8-byte signature: length(4) "IHDR"(4) width(4) height(4) … crc(4)
	binary.BigEndian.PutUint32(raw[16:], 20000)
	binary.BigEndian.PutUint32(raw[20:], 20000)
	binary.BigEndian.PutUint32(raw[29:], crc32.ChecksumIEEE(raw[12:29]))
	start := time.Now()
	if _, _, err := scalePicture(raw); err != errPictureSize {
		t.Fatalf("a 400-megapixel picture: %v, want errPictureSize", err)
	}
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Fatalf("took %s: it was decoded", d)
	}
}

func pngSized(w, h int, see bool) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 200
		if i%4 == 3 {
			img.Pix[i] = 255 // opaque
		}
	}
	if see {
		img.Pix[3] = 0 // one see-through pixel
	}
	var b bytes.Buffer
	png.Encode(&b, img) //nolint:errcheck
	return b.Bytes()
}

func size(t *testing.T, b []byte) (int, int) {
	t.Helper()
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return c.Width, c.Height
}

// CSC-8: a picture fits 1920 px on its long side, keeps its shape, and stays see-through as a PNG.
func TestPicturesFit1920(t *testing.T) {
	for _, c := range []struct{ w, h, ww, wh int }{
		{1920, 1080, 1920, 1080}, // exactly the limit: kept
		{1921, 1000, 1920, 999},
		{1000, 3000, 640, 1920}, // portrait: its height is the long side
		{1920, 1920, 1920, 1920},
		{10, 10, 10, 10},
	} {
		out, ext, err := scalePicture(pngSized(c.w, c.h, false))
		if err != nil || ext != "jpg" {
			t.Fatalf("%dx%d: %v %s", c.w, c.h, err, ext)
		}
		if w, h := size(t, out); w != c.ww || h != c.wh {
			t.Errorf("%dx%d → %dx%d, want %dx%d", c.w, c.h, w, h, c.ww, c.wh)
		}
	}
	if _, ext, _ := scalePicture(pngSized(20, 20, true)); ext != "png" {
		t.Errorf("a see-through picture became %s", ext)
	}
	if _, _, err := scalePicture(pngSized(8000, 5000, false)); err != nil {
		t.Errorf("exactly 40 megapixels: %v", err)
	}
	if _, _, err := scalePicture(pngSized(8001, 5000, false)); err != errPictureSize {
		t.Errorf("just over 40 megapixels: %v", err)
	}
}

// CSC-8: a video is named by its first bytes and its name, which must agree.
func TestVideoKinds(t *testing.T) {
	mp4 := []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}
	webm := []byte{0x1a, 0x45, 0xdf, 0xa3, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, c := range []struct {
		head []byte
		name string
		want string
	}{
		{mp4, "ad.mp4", "mp4"}, {mp4, "AD.M4V", "mp4"}, {webm, "ad.webm", "webm"},
		{mp4, "ad.webm", ""}, {webm, "ad.mp4", ""}, {mp4, "ad.mov", ""}, {mp4[:11], "ad.mp4", ""}, {webm[:3], "ad.webm", ""},
	} {
		if got := videoExt(c.head, c.name); got != c.want {
			t.Errorf("%s (%d bytes): %q, want %q", c.name, len(c.head), got, c.want)
		}
	}
}

// CSC-7: the limits are inclusive — 2 and 30 seconds, 20 ticker lines, 200 letters — and one past each is refused.
func TestSettingsLimits(t *testing.T) {
	ok := func(s Settings) Settings { s.Colours = map[string]string{}; return s }
	line := func(n int) string { return string(bytes.Repeat([]byte("x"), n)) }
	twenty := make([]string, 20)
	for i := range twenty {
		twenty[i] = "line"
	}
	for name, c := range map[string]struct {
		s    Settings
		good bool
	}{
		"2 seconds":       {ok(Settings{PaidSeconds: 2}), true},
		"30 seconds":      {ok(Settings{PaidSeconds: 30}), true},
		"1 second":        {ok(Settings{PaidSeconds: 1}), false},
		"31 seconds":      {ok(Settings{PaidSeconds: 31}), false},
		"20 ticker lines": {ok(Settings{PaidSeconds: 6, Ticker: twenty}), true},
		"21 ticker lines": {ok(Settings{PaidSeconds: 6, Ticker: append(twenty, "one more")}), false},
		"200 letters":     {ok(Settings{PaidSeconds: 6, PaidBig: line(200)}), true},
		"201 letters":     {ok(Settings{PaidSeconds: 6, IdleSmall: line(201)}), false},
		"201 in a ticker": {ok(Settings{PaidSeconds: 6, Ticker: []string{line(201)}}), false},
	} {
		if err := checkSettings(&c.s); (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
	}
	s := ok(Settings{PaidSeconds: 6, Colours: map[string]string{"bg": "  ", "text": " #fff "}})
	s.Colours = map[string]string{"bg": "  ", "text": " #fff "}
	if err := checkSettings(&s); err != nil || len(s.Colours) != 1 || s.Colours["text"] != "#fff" {
		t.Errorf("colours not tidied: %v %v", s.Colours, err)
	}
}
