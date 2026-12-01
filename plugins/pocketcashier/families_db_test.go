package pocketcashier

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"karots-suite/internal/features/families"
)

// PKT-17: the phone's parts carry each family's levels, values (a parent's own
// ones too) and which variant has which values, so its picker works offline.
func TestPKT17_FamiliesInParts(t *testing.T) {
	en, secret := partsFix(t)
	ctx := context.Background()
	var cat, unit int64
	if err := en.db.GetContext(ctx, &cat, `INSERT INTO categories (name) VALUES ('Cases') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	if err := en.db.GetContext(ctx, &unit, `SELECT id FROM units ORDER BY id LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	fid, err := families.NewService(en.db).Create(ctx, families.Input{Name: "Phone case", CategoryID: cat, UnitID: unit, Selling: "1500", Barcode: "FAM-9",
		Levels: []families.LevelInput{{Name: "Model", Values: []string{"S21", "iPhone 14"}},
			{Name: "Colour", Values: []string{"Black"}, Own: []families.OwnInput{{Parent: "iPhone 14", Skip: []string{"Black"}, Values: []string{"Gold"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	rec := en.do(http.MethodGet, "/parts", nil, nil, secret)
	var got struct {
		Families []phoneFamily `json:"families"`
	}
	if err := json.Unmarshal([]byte(body(t, rec)), &got); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d %v", rec.Code, err)
	}
	if len(got.Families) != 1 {
		t.Fatalf("families: %+v", got.Families)
	}
	f := got.Families[0]
	if f.ID != fid || f.Name != "Phone case" || f.Barcode != "FAM-9" || len(f.Levels) != 2 || len(f.Variants) != 2 {
		t.Fatalf("family: %+v", f)
	}
	colour := f.Levels[1]
	if len(colour.Values) != 2 || len(colour.Skips) != 1 {
		t.Fatalf("colour level: %+v", colour)
	}
	for _, v := range f.Variants {
		if v.ProductID == 0 || len(v.ValueIDs) != 2 {
			t.Fatalf("variant: %+v", v)
		}
	}
}
