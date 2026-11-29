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
	// The admin's till on another PC pushes: this screen hears nothing of it.
	s.Admin.From("192.168.1.20:5000")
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

// CSC-1: the kiosk's browser forgets itself at every start (a new browser id), but the till PC is the same:
// its screen still follows it.
func TestATillKeepsItsScreenAfterItsBrowserRestarts(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close)
	k := newScreen(t, s)
	s.Must(t, s.Cashier.Do("POST", base+"/pair", map[string]string{"code": k.Code}, nil))
	again, err := ltest.NewClient(s.H, "0770000002", "1234", "a-fresh-browser-id")
	if err != nil {
		t.Fatal(err)
	}
	var n struct{ Screens int }
	s.Must(t, again.Do("GET", base+"/linked", nil, &n))
	if n.Screens != 1 {
		t.Fatalf("after a restart the till has %d screens", n.Screens)
	}
	ev, _ := stream(t, srv, getTicket(t, s, k.Key).Ticket)
	next(t, ev, "look")
	s.Must(t, again.Do("PUT", base+"/view", map[string]any{"lines": []any{}, "total": 42}, nil))
	if got := next(t, ev, "view"); !strings.Contains(got, `"total":42`) {
		t.Fatalf("view = %s", got)
	}
}

// CSC-12: two cashier PCs selling at once: each screen shows only its own till's sale and cashier.
func TestTwoTillsTwoScreens(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close)
	s.Must(t, s.Admin.Do("POST", "/api/v1/admin/users", map[string]any{"name": "Kamala", "phone": "0770000008", "role": "cashier", "pin": "4321"}, nil))
	s.DB.MustExec(`UPDATE users SET must_change_pin = false WHERE phone = '0770000008'`)
	pc1 := s.Cashier.From("192.168.1.21:4000")
	pc2, err := ltest.NewClient(s.H, "0770000008", "4321", "pc2-browser")
	if err != nil {
		t.Fatal(err)
	}
	pc2.From("192.168.1.22:4000")
	k1, k2 := newScreen(t, s), newScreen(t, s)
	s.Must(t, pc1.Do("POST", base+"/pair", map[string]string{"code": k1.Code}, nil))
	s.Must(t, pc2.Do("POST", base+"/pair", map[string]string{"code": k2.Code}, nil))
	ev1, _ := stream(t, srv, getTicket(t, s, k1.Key).Ticket)
	ev2, _ := stream(t, srv, getTicket(t, s, k2.Key).Ticket)
	next(t, ev1, "look")
	next(t, ev2, "look")
	s.Must(t, pc1.Do("PUT", base+"/view", map[string]any{"lines": []any{}, "total": 111}, nil))
	s.Must(t, pc2.Do("PUT", base+"/view", map[string]any{"lines": []any{}, "total": 222}, nil))
	if got := next(t, ev1, "view"); !strings.Contains(got, `"total":111`) || !strings.Contains(got, `"cashier":"Till One"`) {
		t.Fatalf("screen 1: %s", got)
	}
	if got := next(t, ev2, "view"); !strings.Contains(got, `"total":222`) || !strings.Contains(got, `"cashier":"Kamala"`) {
		t.Fatalf("screen 2: %s", got)
	}
	s.Must(t, pc2.Do("POST", base+"/paid", map[string]any{"change": 9}, nil))
	if got := next(t, ev2, "paid"); !strings.Contains(got, `"change":9`) {
		t.Fatalf("screen 2 paid: %s", got)
	}
	select { // screen 1 heard nothing of till 2
	case e := <-ev1:
		t.Fatalf("screen 1 got till 2's %s %s", e[0], e[1])
	case <-time.After(100 * time.Millisecond):
	}
}
