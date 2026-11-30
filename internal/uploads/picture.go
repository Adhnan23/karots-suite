package uploads

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decodes WebP uploads
)

// ErrNotPicture: the file isn't a PNG, JPEG or WebP.
var ErrNotPicture = errors.New("that file isn't a picture (PNG, JPEG or WebP)")

// ErrPictureSize: more than MaxPixels, read from the picture's header before anything is decoded (a small
// file could otherwise take gigabytes of a 2 GB shop PC's memory).
var ErrPictureSize = errors.New("that picture is too large — 40 megapixels at most (e.g. 8000 × 5000)")

// MaxPixels is the most a picture may hold; MaxPicture the most it may weigh before it's shrunk.
const (
	MaxPixels  = 40_000_000
	MaxPicture = 20 << 20
)

// ScalePicture decodes a PNG / JPEG / WebP, scales it to fit maxPx and re-encodes it: JPEG, or PNG when
// it has see-through parts.
func ScalePicture(src []byte, maxPx int) (out []byte, ext string, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(src))
	if err != nil {
		return nil, "", ErrNotPicture
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > MaxPixels {
		return nil, "", ErrPictureSize
	}
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, "", ErrNotPicture
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, "", ErrNotPicture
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
