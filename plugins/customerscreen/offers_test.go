package customerscreen

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"karots-suite/internal/ledgercheck/ltest"
	"karots-suite/internal/plugin"

	"github.com/shopspring/decimal"
)

// CSC-15: the look carries the offers of every source in the build, less those the admin switched off and any
// that fails; the admin sees every source to switch.
func TestCSC15_OffersFromTheBuildsSources(t *testing.T) {
	deal := plugin.Offer{Key: "a-1", Kind: "Deal", Title: "Tea + Bun", Was: decimal.RequireFromString("160"),
		Now: decimal.RequireFromString("130"), Save: decimal.RequireFromString("30"),
		Items: []plugin.OfferItem{{ProductID: 7, Name: "Tea", Qty: decimal.NewFromInt(1)}}}
	mark := plugin.Offer{Key: "b-9", Kind: "Clearance", Title: "Soap", Was: decimal.NewFromInt(200), Now: decimal.NewFromInt(170), Save: decimal.NewFromInt(30)}
	plugin.SetOfferSourcesForTest(
		plugin.OfferSource{Key: "a", Name: "Deals", List: func(context.Context) ([]plugin.Offer, error) { return []plugin.Offer{deal}, nil }},
		plugin.OfferSource{Key: "b", Name: "Markdowns", List: func(context.Context) ([]plugin.Offer, error) { return []plugin.Offer{mark}, nil }},
		plugin.OfferSource{Key: "c", Name: "Broken", List: func(context.Context) ([]plugin.Offer, error) { return nil, errors.New("down") }},
	)
	t.Cleanup(func() { plugin.SetOfferSourcesForTest() })
	s := ltest.NewShop(t)
	type look struct {
		Settings     Settings
		Offers       []plugin.Offer
		OfferSources []struct{ Key, Name string }
	}
	var l look
	s.Must(t, s.Admin.Do("GET", base+"/look", nil, &l))
	if len(l.Offers) != 2 || l.Offers[0].Key != "a-1" || l.Offers[1].Key != "b-9" || !l.Offers[0].Save.Equal(decimal.NewFromInt(30)) {
		t.Fatalf("every source on at first, a failing one left out: %+v", l.Offers)
	}
	if len(l.OfferSources) != 3 || l.OfferSources[1].Name != "Markdowns" || len(l.Settings.OffersOff) != 0 {
		t.Fatalf("sources %+v, off %v", l.OfferSources, l.Settings.OffersOff)
	}
	st := l.Settings
	st.OffersOff = []string{"b"}
	s.Must(t, s.Admin.Do("PUT", base+"/settings", st, nil))
	l = look{}
	s.Must(t, s.Admin.Do("GET", base+"/look", nil, &l))
	if len(l.Offers) != 1 || l.Offers[0].Key != "a-1" || len(l.Settings.OffersOff) != 1 {
		t.Fatalf("switched off markdowns still shown: %+v / %v", l.Offers, l.Settings.OffersOff)
	}

	plugin.SetOfferSourcesForTest() // a build with no plugin that offers anything
	l = look{}
	s.Must(t, s.Admin.Do("GET", base+"/look", nil, &l))
	if l.Offers == nil || len(l.Offers) != 0 || len(l.OfferSources) != 0 {
		t.Fatalf("no sources: want empty lists, got %+v / %+v", l.Offers, l.OfferSources)
	}
}

// CSC-15: an open screen gets fresh offers every few minutes, with no change to the look (a combo ends, a
// markdown sells out).
func TestCSC15_OpenScreensGetFreshOffers(t *testing.T) {
	var n atomic.Int32
	plugin.SetOfferSourcesForTest(plugin.OfferSource{Key: "a", Name: "Deals", List: func(context.Context) ([]plugin.Offer, error) {
		return []plugin.Offer{{Key: fmt.Sprintf("a-%d", n.Add(1)), Kind: "Deal", Title: "Tea"}}, nil
	}})
	t.Cleanup(func() { plugin.SetOfferSourcesForTest() })
	was := lookEvery
	lookEvery = 50 * time.Millisecond
	t.Cleanup(func() { lookEvery = was })
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close)
	ev, _ := stream(t, srv, getTicket(t, s, newScreen(t, s).Key).Ticket)
	first := next(t, ev, "look")
	again := next(t, ev, "look")
	if !strings.Contains(first, `"key":"a-1"`) || strings.Contains(again, `"key":"a-1"`) || !strings.Contains(again, `"offers":[{"key":"a-`) {
		t.Fatalf("no fresh offers:\n%s\n%s", first, again)
	}
}
