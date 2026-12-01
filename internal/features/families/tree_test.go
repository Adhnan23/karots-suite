package families

import (
	"slices"
	"testing"
)

func names(cs []Combo) []string {
	var out []string
	for _, c := range cs {
		out = append(out, VariantName("Case", c))
	}
	return out
}

// VAR-1/2: shared colours for every model, except a parent with its own.
func TestExpandSharedWithOwn(t *testing.T) {
	model := Level{ID: 1, Position: 1, Values: []Value{
		{ID: 10, Text: "S21", Position: 1}, {ID: 11, Text: "S22", Position: 2},
		{ID: 12, Text: "S23", Position: 3}, {ID: 13, Text: "iPhone 14", Position: 4}}}
	colour := Level{ID: 2, Position: 2, Values: []Value{
		{ID: 20, Text: "Black", Position: 1}, {ID: 21, Text: "Blue", Position: 2}, {ID: 22, Text: "Red", Position: 3},
		{ID: 30, Parent: 13, Text: "Black", Position: 1}, {ID: 31, Parent: 13, Text: "Pink", Position: 2},
		{ID: 32, Parent: 13, Text: "Gold", Position: 3}},
		Skips: []Skip{{Parent: 13, Value: 20}, {Parent: 13, Value: 21}, {Parent: 13, Value: 22}}}
	got := Expand([]Level{model, colour})
	if len(got) != 12 {
		t.Fatalf("VAR-1: %d combos, want 12: %v", len(got), names(got))
	}
	if n := names(got); n[0] != "Case S21 Black" || n[11] != "Case iPhone 14 Gold" || slices.Contains(n, "Case iPhone 14 Red") {
		t.Fatalf("VAR-2: %v", n)
	}
	// The same text under two parents is two values (review focus 1).
	if got[0][1].ID == got[9][1].ID {
		t.Fatal("VAR-2: S21 Black and iPhone 14 Black share a value")
	}
}

func TestExpandOneLevel(t *testing.T) {
	got := Expand([]Level{{ID: 1, Values: []Value{{ID: 2, Text: "Red", Position: 2}, {ID: 1, Text: "Blue", Position: 1}}}})
	if n := names(got); !slices.Equal(n, []string{"Case Blue", "Case Red"}) {
		t.Fatalf("%v", n)
	}
}

// VAR-2 (user, 2026-12-01): own values ADD to the shared ones; a parent leaves out what it ticks off.
func TestExpandExtrasAndLeftOut(t *testing.T) {
	size := Level{ID: 1, Values: []Value{{ID: 10, Text: "S"}, {ID: 11, Text: "L", Position: 1}}}
	colour := Level{ID: 2, Values: []Value{{ID: 20, Text: "Red"}, {ID: 21, Text: "Black", Position: 1},
		{ID: 30, Parent: 10, Text: "Green"}}, Skips: []Skip{{Parent: 11, Value: 20}}}
	got := names(Expand([]Level{size, colour}))
	want := []string{"Case S Red", "Case S Black", "Case S Green", "Case L Black"}
	if !slices.Equal(got, want) {
		t.Fatalf("VAR-2: %v, want %v", got, want)
	}
}

// Three levels; a level-2 value has its own sizes, everything else shared.
func TestExpandThreeLevelsOverrideDeep(t *testing.T) {
	l1 := Level{ID: 1, Values: []Value{{ID: 10, Text: "Men"}, {ID: 11, Text: "Kids", Position: 1}}}
	l2 := Level{ID: 2, Values: []Value{{ID: 20, Text: "Black"}, {ID: 21, Text: "White", Position: 1}}}
	l3 := Level{ID: 3, Values: []Value{
		{ID: 30, Text: "40"}, {ID: 31, Text: "41", Position: 1},
		{ID: 40, Parent: 21, Text: "42"}}, Skips: []Skip{{Parent: 21, Value: 30}, {Parent: 21, Value: 31}}}
	got := names(Expand([]Level{l1, l2, l3}))
	want := []string{"Case Men Black 40", "Case Men Black 41", "Case Men White 42",
		"Case Kids Black 40", "Case Kids Black 41", "Case Kids White 42"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestExpandEmpty(t *testing.T) {
	if Expand(nil) != nil {
		t.Fatal("no levels, no variants")
	}
	if got := Expand([]Level{{ID: 1}}); len(got) != 0 {
		t.Fatalf("a level with no values makes nothing: %v", got)
	}
}
