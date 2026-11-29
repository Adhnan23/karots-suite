package customerscreen

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"karots-suite/internal/apperr"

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
