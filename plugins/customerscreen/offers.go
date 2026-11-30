package customerscreen

import (
	"context"
	"log"
	"slices"

	"karots-suite/internal/plugin"
)

type offerSource struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// shopOffers: the offers of every source in the build that the admin hasn't switched off (CSC-15), and every
// source to switch. A failing source is left out; the others still show.
func shopOffers(ctx context.Context, off []string) ([]plugin.Offer, []offerSource) {
	offers, sources := []plugin.Offer{}, []offerSource{}
	for _, s := range plugin.OfferSources() {
		sources = append(sources, offerSource{s.Key, s.Name})
		if slices.Contains(off, s.Key) {
			continue
		}
		list, err := s.List(ctx)
		if err != nil {
			log.Printf("customerscreen: %s offers: %v", s.Key, err)
			continue
		}
		offers = append(offers, list...)
	}
	return offers, sources
}
