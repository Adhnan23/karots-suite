package battle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"
)

func (c *hclient) put(path string, in any) error {
	b, _ := json.Marshal(in)
	req, _ := http.NewRequestWithContext(context.Background(), "PUT", c.base+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ks-Device", "battle-powercut")
	return c.do(req, nil)
}

// familyForCuts makes the family the power cuts keep changing (VAR-23).
func (s *shop) familyForCuts(t *testing.T) (id, sizes int64) {
	t.Helper()
	var f struct {
		ID     int64
		Levels []struct{ ID int64 }
	}
	s.must(t, s.admin.Do("POST", "/api/v1/admin/families", map[string]any{
		"name": "Cut shoe", "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": "1500",
		"levels": []map[string]any{{"name": "Colour", "values": []string{"Black", "White"}}, {"name": "Size", "values": []string{"40", "41"}}},
	}, &f))
	return f.ID, f.Levels[1].ID
}

// busyFamily renames the family, moves its price and adds / drops sizes until the
// power goes: every change whole or absent — never half-renamed or half-priced
// (VAR-23; the auditor's VAR-1–5 after each cut).
func (s *shop) busyFamily(c *hclient, id, sizes int64, stop chan struct{}) {
	for n := 0; ; n++ {
		select {
		case <-stop:
			return
		default:
		}
		switch rand.IntN(3) {
		case 0:
			c.put(fmt.Sprintf("/api/v1/admin/families/%d", id), map[string]any{ //nolint:errcheck
				"name": fmt.Sprintf("Cut shoe %d", n), "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": fmt.Sprint(1000 + rand.IntN(900))})
		case 1:
			var f struct{ Levels []struct{ Values []struct{ ID int64; ParentID int64; Text string } } }
			if c.get(fmt.Sprintf("/api/v1/admin/families/%d", id), &f) != nil || len(f.Levels) < 2 {
				continue
			}
			var vals []map[string]any
			for _, v := range f.Levels[1].Values {
				if v.ParentID == 0 {
					vals = append(vals, map[string]any{"id": v.ID, "text": v.Text})
				}
			}
			if len(vals) > 1 && rand.IntN(2) == 0 {
				vals = vals[1:]
			} else {
				vals = append(vals, map[string]any{"id": 0, "text": fmt.Sprintf("S%d", n)})
			}
			c.put(fmt.Sprintf("/api/v1/admin/families/%d/levels/%d/values", id, sizes), map[string]any{"parentId": 0, "values": vals}) //nolint:errcheck
		case 2:
			if n%15 != 0 { // a level now and then: names stay within 150 characters
				continue
			}
			c.post(fmt.Sprintf("/api/v1/admin/families/%d/levels", id), map[string]any{"name": fmt.Sprintf("Width %d", n), "value": "Regular"}) //nolint:errcheck
		}
	}
}
