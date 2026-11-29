package customerscreen

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decodes WebP uploads
)

// The slideshow's limits (CSC-8).
const (
	maxVideo   = 50 << 20
	maxPicture = 20 << 20 // what may be uploaded; it is stored scaled down
	maxTotal   = 500 << 20
	maxPx      = 1920
)

var errMedia = errors.New("that file isn't a picture (PNG, JPEG, WebP) or a video (MP4, WebM)")

// errPictureSize: more than maxPixels, read from the picture's header before anything is decoded (a small
// file could otherwise take gigabytes of a 2 GB shop PC's memory).
var errPictureSize = errors.New("that picture is too large — 40 megapixels at most (e.g. 8000 × 5000)")

const maxPixels = 40_000_000

// videoExt names a video by its first bytes and its file name, which must agree: MP4 has an ftyp box
// at byte 4, WebM starts with the EBML mark. "" = not a video we play.
func videoExt(head []byte, name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch {
	case len(head) >= 12 && string(head[4:8]) == "ftyp" && (ext == ".mp4" || ext == ".m4v"):
		return "mp4"
	case len(head) >= 4 && bytes.Equal(head[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}) && ext == ".webm":
		return "webm"
	}
	return ""
}

// scalePicture decodes a PNG / JPEG / WebP, scales it to fit maxPx and re-encodes it: JPEG, or PNG when
// it has see-through parts.
func scalePicture(src []byte) (out []byte, ext string, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(src))
	if err != nil {
		return nil, "", errMedia
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return nil, "", errPictureSize
	}
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, "", errMedia
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, "", errMedia
	}
	if w > maxPx || h > maxPx {
		nw, nh := maxPx, h*maxPx/w
		if h > w {
			nw, nh = w*maxPx/h, maxPx
		}
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	if opaque(img) {
		err, ext = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}), "jpg"
	} else {
		err, ext = png.Encode(&buf, img), "png"
	}
	return buf.Bytes(), ext, err
}

func opaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}
	return false
}

// readHead reads up to n bytes and gives back a reader that still starts at the beginning.
func readHead(r io.Reader, n int) ([]byte, io.Reader, error) {
	head := make([]byte, n)
	k, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, nil, err
	}
	head = head[:k]
	return head, io.MultiReader(bytes.NewReader(head), r), nil
}
