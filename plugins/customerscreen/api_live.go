package customerscreen

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/settings"
	"karots-suite/internal/middleware"

	"github.com/labstack/echo/v4"
)

// maxView bounds a till's view (a long cart is still far under it).
const maxView = 256 << 10

var streamPing = 20 * time.Second

// lookEvery: an open screen gets the look again this often, so its offers stay fresh (CSC-15).
var lookEvery = 5 * time.Minute

// tickets: an EventSource can't send headers and URLs reach logs, so a screen trades its key for a one-time
// ticket that opens its stream once, within a minute (as Pocket Cashier's feed does).
type tickets struct {
	mu sync.Mutex
	m  map[string]ticketFor
}

type ticketFor struct {
	screen int64
	until  time.Time
}

func (t *tickets) issue(screen int64) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	tk := hex.EncodeToString(b)
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = map[string]ticketFor{}
	}
	now := time.Now()
	for k, v := range t.m {
		if now.After(v.until) {
			delete(t.m, k)
		}
	}
	t.m[tk] = ticketFor{screen, now.Add(time.Minute)}
	return tk
}

// take spends a ticket: its screen, or 0 when unknown, used or late.
func (t *tickets) take(tk string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	v, ok := t.m[tk]
	delete(t.m, tk)
	if !ok || time.Now().After(v.until) {
		return 0
	}
	return v.screen
}

type handlers struct{ p *Plugin }

// device is the till PC a request came from: its socket address on the shop's network, the way core finds a
// cashier PC's printers (a kiosk's browser forgets its own id at every start; a header can't move it). Every
// loopback form is the main PC's own till.
func device(c echo.Context) (string, error) {
	host, _, err := net.SplitHostPort(c.Request().RemoteAddr)
	if err != nil {
		host = c.Request().RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return "this PC", nil
	}
	if host == "" {
		return "", apperr.BadRequest("this till has no address")
	}
	return host, nil
}

// readObject reads a JSON object of at most maxView bytes (a view or a paid sale, passed through as is).
func readObject(c echo.Context) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(c.Request().Body, maxView+1))
	var obj map[string]json.RawMessage
	if err == nil && (len(b) > maxView || json.Unmarshal(b, &obj) != nil || obj == nil) {
		err = errors.New("not a JSON object")
	}
	return b, err
}

// view: the till's latest view (core's TillView), kept in memory only (CSC-5), sent to its screens.
func (h handlers) view(c echo.Context) error {
	d, err := device(c)
	if err != nil {
		return err
	}
	b, err := readObject(c)
	if err != nil {
		return apperr.BadRequest("not a till view")
	}
	h.p.hub.push(d, live{Cashier: middleware.CurrentUserName(c), View: b})
	return c.NoContent(http.StatusNoContent)
}

func (h handlers) paid(c echo.Context) error {
	d, err := device(c)
	if err != nil {
		return err
	}
	b, err := readObject(c)
	if err != nil {
		return apperr.BadRequest("not a paid sale")
	}
	h.p.hub.paid(d, b)
	return c.NoContent(http.StatusNoContent)
}

func (h handlers) pair(c echo.Context) error {
	d, err := device(c)
	if err != nil {
		return err
	}
	var in struct {
		Code string `json:"code"`
	}
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("send the code the screen shows")
	}
	id, err := h.p.store.Pair(c.Request().Context(), in.Code, d)
	if errors.Is(err, ErrCode) {
		return apperr.Validation(err.Error())
	}
	if err != nil {
		return err
	}
	h.p.hub.cut(id) // its waiting stream ends: it reconnects following this till
	return c.JSON(http.StatusOK, map[string]int64{"screenId": id})
}

func (h handlers) linked(c echo.Context) error {
	d, err := device(c)
	if err != nil {
		return err
	}
	n, err := h.p.store.LinkedTo(c.Request().Context(), d)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"screens": n})
}

// newScreen: a screen opened for the first time (public: it has no one signed in).
func (h handlers) newScreen(c echo.Context) error {
	ctx := c.Request().Context()
	if err := h.p.store.TidyWaiting(ctx); err != nil {
		return err
	}
	_, key, code, err := h.p.store.NewScreen(ctx)
	if errors.Is(err, ErrTooManyWaiting) {
		return apperr.Validation(err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]string{"key": key, "code": code})
}

func (h handlers) ticket(c echo.Context) error {
	var in struct {
		Key string `json:"key"`
	}
	if err := c.Bind(&in); err != nil || in.Key == "" {
		return apperr.Unauthorized("this screen isn't known")
	}
	sc, err := h.p.store.FreshCode(c.Request().Context(), in.Key)
	if err != nil {
		return apperr.Unauthorized("this screen isn't known")
	}
	return c.JSON(http.StatusOK, map[string]any{"ticket": h.p.tickets.issue(sc.ID), "code": sc.Code, "linked": sc.Device != ""})
}

// lookJSON is the shop's look as a screen draws it: the settings and the slideshow (missing files marked).
func (h handlers) lookJSON(ctx context.Context) ([]byte, error) {
	st, err := h.p.store.Settings(ctx)
	if err != nil {
		return nil, err
	}
	ms, err := h.p.store.MediaList(ctx)
	if err != nil {
		return nil, err
	}
	for i := range ms {
		ms[i].Missing = !h.p.core.Uploads.Exists(ms[i].URL)
	}
	cfg, err := h.p.core.Settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	shop := shopInfo{Name: cfg.ShopName, Logo: cfg.LogoData, Palette: settings.ValidSkin(cfg.Skin)}
	if cfg.ShopNameSi != nil {
		shop.NameLocal = *cfg.ShopNameSi
	}
	if cfg.Address != nil {
		shop.Address = *cfg.Address
	}
	if cfg.Phone != nil {
		shop.Phone = *cfg.Phone
	}
	if shop.Logo == "" && cfg.LogoURL != nil {
		shop.Logo = *cfg.LogoURL
	}
	offers, sources := shopOffers(ctx, st.OffersOff)
	return json.Marshal(map[string]any{"settings": st, "media": ms, "shop": shop, "offers": offers, "offerSources": sources})
}

// shopInfo is what the customer already sees on a receipt, plus the shop's palette.
type shopInfo struct {
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	Logo      string `json:"logo"`
	Palette   string `json:"palette"`
}

// relook sends the look to every open screen after a change (best effort: a screen re-reads it on reconnect).
func (h handlers) relook(ctx context.Context) {
	if b, err := h.lookJSON(ctx); err == nil {
		h.p.hub.look(b)
	}
}

func (h handlers) stream(c echo.Context) error {
	ctx := c.Request().Context()
	id := h.p.tickets.take(c.QueryParam("t"))
	if id == 0 {
		return apperr.Unauthorized("open the screen again")
	}
	sc, err := h.p.store.ScreenByID(ctx, id)
	if err != nil {
		return apperr.Unauthorized("open the screen again")
	}
	look, err := h.lookJSON(ctx)
	if err != nil {
		return err
	}
	s, cur, done := h.p.hub.subscribe(sc.ID, sc.Device)
	defer done()
	h.p.store.Seen(ctx, sc.ID)

	w := c.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	write := func(name string, data []byte) { fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data) }
	write("look", look)
	if cur != nil {
		b, _ := json.Marshal(cur)
		write("view", b)
	}
	w.Flush()
	ping := time.NewTicker(streamPing)
	defer ping.Stop()
	fresh := time.NewTicker(lookEvery)
	defer fresh.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case e, ok := <-s.ch:
			if !ok {
				return nil // cut: unlinked or just paired
			}
			write(e.name, e.data)
		case <-fresh.C:
			if b, err := h.lookJSON(ctx); err == nil {
				write("look", b)
			}
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
			h.p.store.Seen(ctx, sc.ID)
		}
		w.Flush()
	}
}
