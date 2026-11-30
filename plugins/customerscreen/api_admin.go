package customerscreen

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/audit"
	"karots-suite/internal/middleware"
	"karots-suite/internal/uploads"

	"github.com/labstack/echo/v4"
)

func idParam(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.BadRequest("bad id")
	}
	return id, nil
}

func (h handlers) screens(c echo.Context) error {
	ls, err := h.p.store.Screens(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, ls)
}

// unlink stops a screen following its till (CSC-9): its stream ends at once and it shows a code again.
func (h handlers) unlink(c echo.Context) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.p.store.Unlink(c.Request().Context(), id); errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("screen")
	} else if err != nil {
		return err
	}
	h.p.hub.cut(id)
	return c.NoContent(http.StatusNoContent)
}

var colourKeys = map[string]bool{"bg": true, "text": true, "muted": true, "panel": true, "panelText": true,
	"accent": true, "accentText": true, "save": true, "highlight": true, "strip": true, "stripText": true}

// colourValue: a hex colour or a colour function (rgb, hsl, oklch…), nothing that could load or run anything.
var colourValue = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|(rgb|rgba|hsl|hsla|oklch|oklab|lab|lch)\([0-9a-zA-Z.,%/ +-]{1,60}\))$`)

const maxLine = 200

// checkSettings tidies and checks what the admin sent (CSC-7): empty ticker lines dropped, limits kept.
func checkSettings(in *Settings) error {
	ticker := []string{}
	for _, l := range in.Ticker {
		if l = strings.TrimSpace(l); l != "" {
			ticker = append(ticker, l)
		}
	}
	in.Ticker = ticker
	off := []string{}
	for _, k := range in.OffersOff {
		if k = strings.TrimSpace(k); k != "" && len(k) <= 40 {
			off = append(off, k)
		}
	}
	in.OffersOff = off
	switch {
	case len(in.OffersOff) > 30:
		return apperr.Validation("too many offer switches")
	case in.PaidSeconds < 2 || in.PaidSeconds > 30:
		return apperr.Validation("After Pay shows for 2 to 30 seconds")
	case len(in.Ticker) > 20:
		return apperr.Validation("at most 20 ticker lines")
	}
	for _, l := range append([]string{in.IdleBig, in.IdleSmall, in.PaidBig, in.PaidSmall}, in.Ticker...) {
		if utf8.RuneCountInString(l) > maxLine {
			return apperr.Validation("a line is longer than 200 letters")
		}
	}
	if in.Colours == nil {
		in.Colours = map[string]string{}
	}
	for k, v := range in.Colours {
		if !colourKeys[k] {
			return apperr.Validation("unknown colour " + k)
		}
		if v = strings.TrimSpace(v); v == "" {
			delete(in.Colours, k)
		} else if !colourValue.MatchString(v) {
			return apperr.Validation("not a colour: " + v)
		} else {
			in.Colours[k] = v
		}
	}
	return nil
}

func (h handlers) audit(c echo.Context, id, detail string) {
	h.p.core.Audit.Record(c.Request().Context(), middleware.CurrentUserID(c), audit.ActionSettings, "customerscreen", id, detail)
}

// look is what a screen draws (settings, slideshow, shop), for the admin page's live preview.
func (h handlers) look(c echo.Context) error {
	b, err := h.lookJSON(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSONBlob(http.StatusOK, b)
}

func (h handlers) getSettings(c echo.Context) error {
	st, err := h.p.store.Settings(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, st)
}

func (h handlers) putSettings(c echo.Context) error {
	ctx := c.Request().Context()
	var in Settings
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("bad settings")
	}
	if err := checkSettings(&in); err != nil {
		return err
	}
	cur, err := h.p.store.Settings(ctx) // read first: once saved, the answer is what was saved (PLG-4)
	if err != nil {
		return err
	}
	if err := h.p.store.SaveSettings(ctx, in); err != nil {
		return err
	}
	in.Design = cur.Design
	h.audit(c, "", "customer screen settings")
	h.relook(ctx)
	return c.JSON(http.StatusOK, in)
}

var designs = map[string]bool{"poster": true, "split": true, "clock": true, "tiles": true}

// putDesign is the system user's (CSC-6; the route carries RequireSystemUser).
func (h handlers) putDesign(c echo.Context) error {
	var in struct {
		Design string `json:"design"`
	}
	if err := c.Bind(&in); err != nil || !designs[in.Design] {
		return apperr.Validation("pick a design: poster, split, clock or tiles")
	}
	cur, err := h.p.store.Settings(c.Request().Context()) // read first: once saved, the answer is what was saved
	if err != nil {
		return err
	}
	if err := h.p.store.SetDesign(c.Request().Context(), in.Design); err != nil {
		return err
	}
	cur.Design = in.Design
	h.audit(c, "", "customer screen design: "+in.Design)
	h.relook(c.Request().Context())
	return c.JSON(http.StatusOK, cur)
}

func (h handlers) media(c echo.Context) error {
	ms, err := h.p.store.MediaList(c.Request().Context())
	if err != nil {
		return err
	}
	for i := range ms {
		ms[i].Missing = !h.p.core.Uploads.Exists(ms[i].URL)
	}
	return c.JSON(http.StatusOK, ms)
}

// upload saves a picture (scaled) or a video (as it is) into the uploads folder, then lists it (CSC-8).
// A refused file never stays on disk.
func (h handlers) upload(c echo.Context) error {
	ctx := c.Request().Context()
	fh, err := c.FormFile("file")
	if err != nil {
		return apperr.BadRequest("choose a picture or a video")
	}
	f, err := fh.Open()
	if err != nil {
		return apperr.BadRequest("could not read the file")
	}
	defer f.Close()
	head, r, err := readHead(f, 16)
	if err != nil {
		return err
	}
	up := h.p.core.Uploads
	m := Media{Name: strings.TrimSuffix(filepath.Base(fh.Filename), filepath.Ext(fh.Filename)), Seconds: 8}
	if ext := videoExt(head, fh.Filename); ext != "" {
		m.Kind = "video"
		m.URL, m.Size, err = up.Save("customerscreen", ext, r, maxVideo)
		if errors.Is(err, uploads.ErrTooBig) {
			return apperr.Validation("a video can be 50 MB at most")
		}
	} else {
		data, rerr := io.ReadAll(io.LimitReader(r, maxPicture+1))
		if rerr != nil {
			return rerr
		}
		if len(data) > maxPicture {
			return apperr.Validation("a picture can be 20 MB at most")
		}
		pic, ext, perr := scalePicture(data)
		if perr != nil {
			return apperr.Validation(perr.Error())
		}
		m.Kind = "picture"
		m.URL, m.Size, err = up.Save("customerscreen", ext, bytes.NewReader(pic), maxPicture)
	}
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			up.Remove(m.URL) //nolint:errcheck // best effort: a refused file goes
		}
	}()
	total, err := h.p.store.MediaTotal(ctx)
	if err != nil {
		return err
	}
	if total+m.Size > maxTotal {
		return apperr.Validation("the slideshow can hold 500 MB in all — delete something first")
	}
	if m, err = h.p.store.AddMedia(ctx, m); err != nil {
		return err
	}
	keep = true
	h.audit(c, strconv.FormatInt(m.ID, 10), "customer screen: added "+m.Kind+" "+m.Name)
	h.relook(ctx)
	return c.JSON(http.StatusCreated, m)
}

func (h handlers) order(c echo.Context) error {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("send the files in their new order")
	}
	if err := h.p.store.ReorderMedia(c.Request().Context(), in.IDs); err != nil {
		return err
	}
	h.relook(c.Request().Context())
	return h.media(c)
}

func (h handlers) seconds(c echo.Context) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in struct {
		Seconds int `json:"seconds"`
	}
	if err := c.Bind(&in); err != nil || in.Seconds < 2 || in.Seconds > 120 {
		return apperr.Validation("a picture shows for 2 to 120 seconds")
	}
	if err := h.p.store.UpdateMedia(c.Request().Context(), id, in.Seconds); errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("file")
	} else if err != nil {
		return err
	}
	h.relook(c.Request().Context())
	return c.NoContent(http.StatusNoContent)
}

// deleteMedia removes the row, then its file.
func (h handlers) deleteMedia(c echo.Context) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	url, err := h.p.store.DeleteMedia(c.Request().Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("file")
	} else if err != nil {
		return err
	}
	h.p.core.Uploads.Remove(url) //nolint:errcheck // a file already gone is fine
	h.audit(c, strconv.FormatInt(id, 10), "customer screen: deleted a file")
	h.relook(c.Request().Context())
	return c.NoContent(http.StatusNoContent)
}
