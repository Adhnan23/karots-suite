package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"regexp"

	"karots-suite/internal/apperr"
	"karots-suite/internal/uploads"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// A product's picture (PIC-1): uploaded on its own, shrunk to fit pictureMaxPx and kept
// in uploads/products; the product form then saves the address with the product.
const pictureMaxPx = 600

// productPicture is the only address a product's picture may have: one upload gave.
var productPicture = regexp.MustCompile(`^/uploads/products/[0-9a-f]+\.(jpg|png)$`)

func (h *handlers) registerAdminProductPicture(g *echo.Group) {
	g.POST("/products/picture", h.AdminProductPicture, echomw.BodyLimit("21M"))
}

func (h *handlers) uploadsDir() uploads.Dir { return uploads.Dir{Root: h.d.Cfg.UploadsFolder()} }

// pictureMissing: a product names a picture whose file isn't there (PIC-5).
func (h *handlers) pictureMissing(url string) bool { return url != "" && !h.uploadsDir().Exists(url) }

func (h *handlers) AdminProductPicture(c echo.Context) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return apperr.BadRequest("choose a picture")
	}
	if fh.Size > uploads.MaxPicture {
		return apperr.Validation("that picture is too big — 20 MB at most")
	}
	f, err := fh.Open()
	if err != nil {
		return apperr.BadRequest("couldn't read the picture")
	}
	defer f.Close()
	src, err := io.ReadAll(io.LimitReader(f, uploads.MaxPicture+1))
	if err != nil || len(src) > uploads.MaxPicture {
		return apperr.Validation("that picture is too big — 20 MB at most")
	}
	pic, ext, err := uploads.ScalePicture(src, pictureMaxPx)
	if errors.Is(err, uploads.ErrNotPicture) || errors.Is(err, uploads.ErrPictureSize) {
		return apperr.Validation(err.Error())
	}
	if err != nil {
		return apperr.Internal("couldn't shrink the picture", err)
	}
	url, _, err := h.uploadsDir().Save("products", ext, bytes.NewReader(pic), uploads.MaxPicture)
	if err != nil {
		return apperr.Internal("couldn't keep the picture", err)
	}
	return c.JSON(http.StatusCreated, PictureUploaded{URL: url})
}
