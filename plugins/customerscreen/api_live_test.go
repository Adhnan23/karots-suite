package customerscreen

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"karots-suite/internal/ledgercheck/ltest"
)

type screenKeys struct{ Key, Code string }
type ticket struct {
	Ticket, Code string
	Linked       bool
}

func newScreen(t *testing.T, s *ltest.Shop) screenKeys {
	t.Helper()
	var k screenKeys
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/screens", nil, &k))
	return k
}

func getTicket(t *testing.T, s *ltest.Shop, key string) ticket {
	t.Helper()
	var tk ticket
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/ticket", map[string]string{"key": key}, &tk))
	return tk
}

// stream opens a screen's event stream on a real HTTP server and hands back its events as they come.
func stream(t *testing.T, srv *httptest.Server, tk string) (<-chan [2]string, *http.Response) {
	t.Helper()
	res, err := http.Get(srv.URL + "/api/v1/x/customerscreen/stream?t=" + tk)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	out := make(chan [2]string, 32)
	if res.StatusCode != http.StatusOK {
		close(out)
		return out, res
	}
	go func() {
		defer close(out)
		sc := bufio.NewScanner(res.Body)
		var name string
		for sc.Scan() {
			line := sc.Text()
			if v, ok := strings.CutPrefix(line, "event: "); ok {
				name = v
			} else if v, ok := strings.CutPrefix(line, "data: "); ok {
				out <- [2]string{name, v}
			}
		}
	}()
	return out, res
}

func next(t *testing.T, ev <-chan [2]string, name string) string {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case e, ok := <-ev:
			if !ok {
				t.Fatalf("stream ended before %s", name)
			}
			if e[0] == name {
				return e[1]
			}
		case <-deadline:
			t.Fatalf("no %s event", name)
		}
	}
}

func TestPairThenTheScreenFollowsTheTill(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close) // after the streams close (cleanups run last-in first-out)
	k := newScreen(t, s)
	if len(k.Code) != 6 || len(k.Key) != 64 {
		t.Fatalf("screen: %+v", k)
	}
	tk := getTicket(t, s, k.Key)
	if tk.Linked || tk.Code != k.Code {
		t.Fatalf("waiting screen's ticket: %+v", tk)
	}
	ev, _ := stream(t, srv, tk.Ticket)
	next(t, ev, "look")

	var n struct{ Screens int }
	s.Must(t, s.Cashier.Do("GET", "/api/v1/x/customerscreen/linked", nil, &n))
	if n.Screens != 0 {
		t.Fatalf("linked before pairing: %d", n.Screens)
	}
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": k.Code}, nil))
	for range ev { // pairing ends the waiting stream (CSC-9): the screen reconnects
	}
	s.Must(t, s.Cashier.Do("GET", "/api/v1/x/customerscreen/linked", nil, &n))
	if n.Screens != 1 {
		t.Fatalf("linked after pairing: %d", n.Screens)
	}

	tk = getTicket(t, s, k.Key)
	if !tk.Linked || tk.Code != "" {
		t.Fatalf("linked screen's ticket: %+v", tk)
	}
	ev, _ = stream(t, srv, tk.Ticket)
	next(t, ev, "look")
	s.Must(t, s.Cashier.Do("PUT", "/api/v1/x/customerscreen/view", map[string]any{"lines": []map[string]any{{"key": 1, "name": "Panadol 500mg"}}, "total": 240}, nil))
	got := next(t, ev, "view")
	if !strings.Contains(got, `"cashier":"Till One"`) || !strings.Contains(got, "Panadol 500mg") {
		t.Fatalf("view = %s", got)
	}
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/paid", map[string]any{"total": 240, "given": 300, "change": 60}, nil))
	if got := next(t, ev, "paid"); !strings.Contains(got, `"change":60`) {
		t.Fatalf("paid = %s", got)
	}

	// CSC-5: nothing of the view is kept in the database.
	var hits int
	s.Must(t, s.DB.Get(&hits, `SELECT count(*) FROM cs_screens s, cs_settings c WHERE row_to_json(s)::text || row_to_json(c)::text LIKE '%Panadol%'`))
	if hits != 0 {
		t.Fatal("a till view reached the database (CSC-5)")
	}
	s.Audit(t)
}

func TestAReconnectingScreenGetsTheLatestViewAtOnce(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close) // after the streams close (cleanups run last-in first-out)
	k := newScreen(t, s)
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": k.Code}, nil))
	s.Must(t, s.Cashier.Do("PUT", "/api/v1/x/customerscreen/view", map[string]any{"lines": []any{}, "total": 99}, nil))
	ev, _ := stream(t, srv, getTicket(t, s, k.Key).Ticket)
	if got := next(t, ev, "view"); !strings.Contains(got, `"total":99`) {
		t.Fatalf("view = %s", got)
	}
}

func TestTicketsAndKeysAreChecked(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close) // after the streams close (cleanups run last-in first-out)
	k := newScreen(t, s)
	if err := s.Cashier.Do("POST", "/api/v1/x/customerscreen/ticket", map[string]string{"key": "nope"}, nil); err == nil {
		t.Fatal("a ticket for an unknown key (CSC-9)")
	}
	for _, tk := range []string{"", "nope"} {
		if _, res := stream(t, srv, tk); res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("stream with ticket %q: %d", tk, res.StatusCode)
		}
	}
	tk := getTicket(t, s, k.Key).Ticket
	stream(t, srv, tk)
	if _, res := stream(t, srv, tk); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a used ticket: %d", res.StatusCode)
	}
	if err := s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": "000000"}, nil); err == nil {
		t.Fatal("a wrong code paired (CSC-1)")
	}
	if err := s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": k.Code}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": k.Code}, nil); err == nil {
		t.Fatal("a used code paired (CSC-1)")
	}
}

func TestUnlinkCutsTheStreamAndAnotherTillIsNotSeen(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close) // after the streams close (cleanups run last-in first-out)
	k := newScreen(t, s)
	s.Must(t, s.Cashier.Do("POST", "/api/v1/x/customerscreen/pair", map[string]string{"code": k.Code}, nil))
	ev, _ := stream(t, srv, getTicket(t, s, k.Key).Ticket)
	next(t, ev, "look")
	// The admin's own till (another device) pushes: this screen hears nothing of it.
	s.Must(t, s.Admin.Do("PUT", "/api/v1/x/customerscreen/view", map[string]any{"lines": []any{}, "total": 7}, nil))
	var screens []struct{ ID int64 }
	s.Must(t, s.Admin.Do("GET", "/api/v1/x/customerscreen/screens", nil, &screens))
	if len(screens) != 1 {
		t.Fatalf("screens: %+v", screens)
	}
	s.Must(t, s.Admin.Do("DELETE", "/api/v1/x/customerscreen/screens/"+jsonID(screens[0].ID), nil, nil))
	for e := range ev {
		if e[0] == "view" {
			t.Fatalf("heard another till: %s", e[1])
		}
	}
	if tk := getTicket(t, s, k.Key); tk.Linked || len(tk.Code) != 6 {
		t.Fatalf("after unlink: %+v", tk)
	}
}

func jsonID(id int64) string { b, _ := json.Marshal(id); return string(b) }
