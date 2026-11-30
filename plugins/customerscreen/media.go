package customerscreen

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"karots-suite/internal/uploads"
)

// The slideshow's limits (CSC-8).
const (
	maxVideo   = 50 << 20
	maxPicture = uploads.MaxPicture // what may be uploaded; it is stored scaled down
	maxTotal   = 500 << 20
	maxPx      = 1920
)

var errMedia = errors.New("that file isn't a picture (PNG, JPEG, WebP) or a video (MP4, WebM)")

var errPictureSize = uploads.ErrPictureSize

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

// scalePicture is core's (uploads.ScalePicture) at the slideshow's size, with the slideshow's own words.
func scalePicture(src []byte) ([]byte, string, error) {
	out, ext, err := uploads.ScalePicture(src, maxPx)
	if errors.Is(err, uploads.ErrNotPicture) {
		err = errMedia
	}
	return out, ext, err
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
