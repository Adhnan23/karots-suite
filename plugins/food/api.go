package food

import (
	"net/http"

	"karots-suite/internal/features/reports"

	"github.com/labstack/echo/v4"
)

// The plugin's own JSON, mirrored by hand in web/src/plugins/food/types.ts.
// Money and quantities are decimal strings.

type FiguresDTO struct {
	PutOut string    `json:"putOut"`
	Should string    `json:"should"`
	Gap    string    `json:"gap"`
	Lines  []LineDTO `json:"lines"`
}

type LineDTO struct {
	ProductID   int64   `json:"productId"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	PutOutQty   string  `json:"putOutQty"`
	PutOutWorth string  `json:"putOutWorth"`
	ExpectedQty string  `json:"expectedQty"`
	Ratio       *string `json:"ratio"` // null unless both quantities are above zero
}

func figuresDTO(f Figures) FiguresDTO {
	out := FiguresDTO{PutOut: f.PutOut.StringFixed(2), Should: f.Should.StringFixed(2), Gap: f.Gap.StringFixed(2), Lines: []LineDTO{}}
	for _, l := range f.Lines {
		d := LineDTO{ProductID: l.ProductID, Name: l.Name, Unit: l.Unit, PutOutQty: l.PutOutQty.String(),
			PutOutWorth: l.PutOutWorth.StringFixed(2), ExpectedQty: l.ExpectedQty.String()}
		if l.Ratio.Valid {
			r := l.Ratio.Decimal.StringFixed(4)
			d.Ratio = &r
		}
		out.Lines = append(out.Lines, d)
	}
	return out
}

// figures answers a period's figures: ?from=&to= (inclusive shop days).
func (h handlers) figures(c echo.Context) error {
	from, to, err := reports.ParseRange(c.QueryParam("from"), c.QueryParam("to"))
	if err != nil {
		return err
	}
	f, err := Compute(c.Request().Context(), h.p.core.DB, from, to)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, figuresDTO(f))
}
