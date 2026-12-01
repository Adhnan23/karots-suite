package api

import "testing"

// VAR-18: what search shows for a family of S21 / S22 × Black / Blue / Red + iPhone Gold.
func TestFoldFamilies(t *testing.T) {
	type v struct {
		id   int64
		vals []string
	}
	all := []v{{1, []string{"S21", "Black"}}, {2, []string{"S21", "Blue"}}, {3, []string{"S22", "Black"}},
		{4, []string{"S22", "Blue"}}, {5, []string{"S22", "Red"}}, {6, []string{"iPhone", "Gold"}}}
	rows := func(ids ...int64) ([]TillProduct, map[int64][]string) {
		vals := map[int64][]string{}
		out := []TillProduct{{ID: 100, Name: "Tape"}}
		for _, x := range all {
			for _, id := range ids {
				if x.id == id {
					out = append(out, TillProduct{ID: x.id, FamilyID: 9})
					vals[x.id] = x.vals
				}
			}
		}
		return out, vals
	}
	cases := []struct {
		query string
		ids   []int64
		want  []int64 // row ids; -9 = the family card
	}{
		{"case", []int64{1, 2, 3, 4, 5, 6}, []int64{100, -9}},
		{"black", []int64{1, 3}, []int64{100, 1, 3}},
		{"case s22 black", []int64{3}, []int64{100, 3}},
		{"case s2", []int64{1, 2, 3, 4, 5}, []int64{100, -9}},
		{"case s22", []int64{3, 4, 5}, []int64{100, 3, 4, 5}},
	}
	for _, c := range cases {
		r, vals := rows(c.ids...)
		got := foldFamilies(r, vals, c.query)
		var ids []int64
		for _, g := range got {
			ids = append(ids, g.ID)
		}
		if len(ids) != len(c.want) {
			t.Errorf("%q: %v, want %v", c.query, ids, c.want)
			continue
		}
		for i := range ids {
			if ids[i] != c.want[i] {
				t.Errorf("%q: %v, want %v", c.query, ids, c.want)
				break
			}
		}
	}
	// A menu card: two variants fold, one stays itself.
	r, _ := rows(1, 2)
	if got := foldFamilies(r, nil, ""); len(got) != 2 || !got[1].IsFamily {
		t.Errorf("menu: %+v", got)
	}
	r, _ = rows(1)
	if got := foldFamilies(r, nil, ""); len(got) != 2 || got[1].IsFamily {
		t.Errorf("menu, one variant: %+v", got)
	}
}
