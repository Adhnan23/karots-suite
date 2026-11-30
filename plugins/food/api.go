package food

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"karots-suite/internal/apperr"
	"karots-suite/internal/datetime"
	"karots-suite/internal/features/auth"
	"karots-suite/internal/features/reports"
	"karots-suite/internal/middleware"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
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

type ReviewDTO struct {
	ID       int64     `json:"id"`
	Kind     string    `json:"kind"`
	FromDay  string    `json:"fromDay"`
	ToDay    string    `json:"toDay"` // the last day, inclusive
	PutOut   string    `json:"putOut"`
	Should   string    `json:"should"`
	Gap      string    `json:"gap"`
	Profit   string    `json:"profit"`
	LeftOut  bool      `json:"leftOut"`
	Note     string    `json:"note"`
	ClosedAt time.Time `json:"closedAt"`
	Lines    []LineDTO `json:"lines"`
}

func reviewDTO(r Review) ReviewDTO {
	f := figuresDTO(Figures{PutOut: r.PutOut, Should: r.Should, Gap: r.Gap, Lines: r.Lines})
	return ReviewDTO{ID: r.ID, Kind: r.Kind, FromDay: r.FromDay.Format("2006-01-02"), ToDay: r.ToDay.AddDate(0, 0, -1).Format("2006-01-02"),
		PutOut: f.PutOut, Should: f.Should, Gap: f.Gap, Profit: r.Profit.StringFixed(2), LeftOut: r.LeftOut, Note: r.Note,
		ClosedAt: r.ClosedAt, Lines: f.Lines}
}

func (h handlers) reviews(c echo.Context) error {
	rs, err := List(c.Request().Context(), h.p.core.DB)
	if err != nil {
		return apperr.Internal("failed to list the reviews", err)
	}
	out := make([]ReviewDTO, len(rs))
	for i, r := range rs {
		out[i] = reviewDTO(r)
	}
	return c.JSON(http.StatusOK, out)
}

// closeReview closes {kind, fromDay} (admin only, FOOD-5).
func (h handlers) closeReview(c echo.Context) error {
	if middleware.CurrentRole(c) != auth.RoleAdmin {
		return apperr.Forbidden("only an admin closes a review")
	}
	var in struct{ Kind, FromDay string }
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid review")
	}
	day, err := time.ParseInLocation("2006-01-02", in.FromDay, datetime.Location)
	if err != nil {
		return apperr.Validation("fromDay must be YYYY-MM-DD")
	}
	r, err := Close(c.Request().Context(), h.p.core.DB, in.Kind, day, middleware.CurrentUserID(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reviewDTO(r))
}

// leftOut marks a closed review in or out of learning, with a note (admin only).
func (h handlers) leftOut(c echo.Context) error {
	if middleware.CurrentRole(c) != auth.RoleAdmin {
		return apperr.Forbidden("only an admin leaves a review out")
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return apperr.BadRequest("invalid review id")
	}
	var in struct {
		LeftOut bool   `json:"leftOut"`
		Note    string `json:"note"`
	}
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid request")
	}
	if err := SetLeftOut(c.Request().Context(), h.p.core.DB, id, in.LeftOut, strings.TrimSpace(in.Note)); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

type SuggestionDTO struct {
	ComponentID int64             `json:"componentId"`
	Name        string            `json:"name"`
	Unit        string            `json:"unit"`
	Ratio       string            `json:"ratio"`
	Ratios      []string          `json:"ratios"`
	Recipes     []RecipeChangeDTO `json:"recipes"`
}

type RecipeChangeDTO struct {
	ProductID int64  `json:"productId"`
	Name      string `json:"name"`
	Yield     bool   `json:"yield"` // "makes n from one": the amount is a yield, divided by the ratio
	Before    string `json:"before"`
	After     string `json:"after"`
}

type CreepDTO struct {
	RecipeID    int64  `json:"recipeId"`
	ComponentID int64  `json:"componentId"`
	Recipe      string `json:"recipe"`
	Component   string `json:"component"`
	First       string `json:"first"`
	Now         string `json:"now"`
}

type LearningDTO struct {
	Suggestions []SuggestionDTO `json:"suggestions"`
	Creep       []CreepDTO      `json:"creep"`
}

// learning answers the suggestions and the creeping amounts (FOOD-6, FOOD-7).
func (h handlers) learning(c echo.Context) error {
	ctx := c.Request().Context()
	ss, err := Suggestions(ctx, h.p.core.DB, 0)
	if err != nil {
		return apperr.Internal("failed to read the suggestions", err)
	}
	cr, err := Creeping(ctx, h.p.core.DB)
	if err != nil {
		return apperr.Internal("failed to read the recipes", err)
	}
	out := LearningDTO{Suggestions: []SuggestionDTO{}, Creep: []CreepDTO{}}
	for _, s := range ss {
		d := SuggestionDTO{ComponentID: s.ComponentID, Name: s.Name, Unit: s.Unit, Ratio: s.Ratio.StringFixed(4), Recipes: []RecipeChangeDTO{}}
		for _, r := range s.Ratios {
			d.Ratios = append(d.Ratios, r.StringFixed(4))
		}
		for _, r := range s.Recipes {
			d.Recipes = append(d.Recipes, RecipeChangeDTO{r.ProductID, r.Name, r.Yield, r.Before.String(), r.After.String()})
		}
		out.Suggestions = append(out.Suggestions, d)
	}
	for _, r := range cr {
		out.Creep = append(out.Creep, CreepDTO{r.RecipeID, r.ComponentID, r.Recipe, r.Component, r.First.String(), r.Now.String()})
	}
	return c.JSON(http.StatusOK, out)
}

// decideSuggestion applies or dismisses {ratio} — the ratio the owner was shown (admin only).
func (h handlers) decideSuggestion(apply bool) echo.HandlerFunc {
	return func(c echo.Context) error {
		if middleware.CurrentRole(c) != auth.RoleAdmin {
			return apperr.Forbidden("only an admin changes recipes")
		}
		id, err := strconv.ParseInt(c.Param("componentId"), 10, 64)
		if err != nil {
			return apperr.BadRequest("invalid ingredient id")
		}
		var in struct {
			Ratio string `json:"ratio"`
		}
		if err := c.Bind(&in); err != nil {
			return apperr.BadRequest("invalid request")
		}
		ratio, err := decimal.NewFromString(in.Ratio)
		if err != nil {
			return apperr.Validation("send the ratio you were shown")
		}
		do := Dismiss
		if apply {
			do = Apply
		}
		if err := do(c.Request().Context(), h.p.core.DB, id, ratio, middleware.CurrentUserID(c)); err != nil {
			return err
		}
		return c.NoContent(http.StatusNoContent)
	}
}
