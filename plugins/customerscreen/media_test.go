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
