package customerscreen

import (
	"strings"
	"testing"
	"time"
)

func recv(t *testing.T, s *sub) event {
	t.Helper()
	select {
	case e, ok := <-s.ch:
		if !ok {
			t.Fatal("stream closed")
		}
		return e
	case <-time.After(time.Second):
		t.Fatal("nothing came")
	}
	return event{}
}

func quiet(t *testing.T, s *sub) {
	t.Helper()
	select {
	case e, ok := <-s.ch:
		if ok {
			t.Fatalf("got %s %s", e.name, e.data)
		}
	case <-time.After(30 * time.Millisecond):
	}
}

func TestEveryScreenOnATillGetsItsPushAndNoOtherTill(t *testing.T) {
	h := newHub()
	a1, _, done1 := h.subscribe(1, "till-a")
	a2, _, done2 := h.subscribe(2, "till-a")
	b, _, done3 := h.subscribe(3, "till-b")
	defer done1()
	defer done2()
	defer done3()
	h.push("till-a", live{Cashier: "Nimal", View: []byte(`{"total":120}`)})
	for _, s := range []*sub{a1, a2} {
		if e := recv(t, s); e.name != "view" || !strings.Contains(string(e.data), `"Nimal"`) || !strings.Contains(string(e.data), `"total":120`) {
			t.Fatalf("got %s %s", e.name, e.data)
		}
	}
	quiet(t, b)
}

func TestALateScreenGetsTheLatestViewAtOnce(t *testing.T) {
	h := newHub()
	h.push("till-a", live{Cashier: "Nimal", View: []byte(`{"total":1}`)})
	h.push("till-a", live{Cashier: "Nimal", View: []byte(`{"total":2}`)})
	_, cur, done := h.subscribe(1, "till-a")
	defer done()
	if cur == nil || !strings.Contains(string(cur.View), `"total":2`) {
		t.Fatalf("latest = %+v", cur)
	}
	if _, none, d := h.subscribe(2, "till-z"); none != nil {
		d()
		t.Fatal("a till that never pushed has a view")
	} else {
		d()
	}
}

func TestCutClosesThatScreenOnly(t *testing.T) {
	h := newHub()
	a1, _, done1 := h.subscribe(1, "till-a")
	a2, _, done2 := h.subscribe(2, "till-a")
	defer done1()
	defer done2()
	h.cut(1)
	if _, ok := <-a1.ch; ok {
		t.Fatal("screen 1 still open")
	}
	h.paid("till-a", []byte(`{"change":50}`))
	if e := recv(t, a2); e.name != "paid" {
		t.Fatalf("screen 2 got %s", e.name)
	}
}

func TestLookGoesToEveryScreen(t *testing.T) {
	h := newHub()
	a, _, d1 := h.subscribe(1, "till-a")
	w, _, d2 := h.subscribe(2, "") // waiting for a till
	defer d1()
	defer d2()
	h.look([]byte(`{"design":"tiles"}`))
	for _, s := range []*sub{a, w} {
		if e := recv(t, s); e.name != "look" {
			t.Fatalf("got %s", e.name)
		}
	}
}

func TestASlowScreenNeverHoldsUpTheTill(t *testing.T) {
	h := newHub()
	s, _, done := h.subscribe(1, "till-a")
	defer done()
	start := time.Now()
	for i := range 500 {
		h.push("till-a", live{View: []byte(`{"n":` + string(rune('0'+i%10)) + `}`)})
	}
	if d := time.Since(start); d > 50*time.Millisecond {
		t.Fatalf("500 pushes to a screen that reads nothing took %s", d)
	}
	var last event
	for len(s.ch) > 0 {
		last = <-s.ch
	}
	if !strings.Contains(string(last.data), `"n":9`) {
		t.Fatalf("the newest view was dropped: %s", last.data)
	}
}

func TestAfterDoneNothingIsSent(t *testing.T) {
	h := newHub()
	_, _, done := h.subscribe(1, "till-a")
	done()
	h.push("till-a", live{View: []byte(`{}`)}) // must not panic on a closed channel
	h.cut(1)
	if n := len(h.subs["till-a"]); n != 0 {
		t.Fatalf("%d subscribers left", n)
	}
}
