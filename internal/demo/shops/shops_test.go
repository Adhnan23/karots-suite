package shops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const root = "../../.."

func TestBuiltInsAreTheSix(t *testing.T) {
	want := map[string][]string{
		"grocery":  nil,
		"pharmacy": {"pharmacy", "alternatives", "catalogue", "productplus", "requests"},
		"phone":    {"repairs", "recharge", "combos", "documents"},
		"hardware": {"clearance", "productplus", "documents", "requests"},
		"kottu":    {"food"},
	}
	got := BuiltIn()
	if len(got) != 6 {
		t.Fatalf("%d built-in shops, want 6", len(got))
	}
	for _, p := range got {
		if p.Key == "everything" {
			continue
		}
		w, ok := want[p.Key]
		if !ok || !slices.Equal(p.Plugins, w) {
			t.Errorf("%s plugins = %v, want %v", p.Key, p.Plugins, w)
		}
	}
}

func TestEverythingHasAll(t *testing.T) {
	p, _ := ByKey("everything")
	dirs, _ := filepath.Glob(filepath.Join(root, "plugins", "*", "plugin.json"))
	if len(p.Plugins) != len(dirs) {
		t.Fatalf("everything has %d plugins, %d are compiled", len(p.Plugins), len(dirs))
	}
	// the demo binary compiles them all (Food was missing once: plugin.Only panicked)
	src, _ := os.ReadFile(filepath.Join(root, "internal/demo/allplugins/allplugins.go"))
	for _, k := range p.Plugins {
		if !strings.Contains(string(src), `"karots-suite/plugins/`+k+`"`) {
			t.Errorf("allplugins doesn't import %s", k)
		}
	}
}

func TestBuiltInsAreReal(t *testing.T) {
	for _, p := range append(BuiltIn(), Custom([]string{"repairs"}, "", "")) {
		if _, err := os.Stat(filepath.Join(root, "web/src/theme/palettes/dock", p.Palette+".css")); err != nil {
			t.Errorf("%s: palette %q doesn't exist", p.Key, p.Palette)
		}
		if _, err := os.Stat(filepath.Join(root, "web/src/features/print/styles", p.ReceiptStyle)); err != nil {
			t.Errorf("%s: receipt style %q doesn't exist", p.Key, p.ReceiptStyle)
		}
		for _, k := range p.Plugins {
			if _, err := os.Stat(filepath.Join(root, "plugins", k, "plugin.json")); err != nil {
				t.Errorf("%s: plugin %q isn't compiled", p.Key, k)
			}
		}
		if len(p.Logins) != 5 || len(p.Staff) < 2 || p.Volume <= 0 {
			t.Errorf("%s: logins %d, staff %d, volume %d", p.Key, len(p.Logins), len(p.Staff), p.Volume)
		}
	}
}

// The launcher hands a shop to its child as JSON: nothing it trades on may be lost.
func TestProfileSurvivesJSON(t *testing.T) {
	p, _ := ByKey("phone")
	b, _ := json.Marshal(p)
	var back Profile
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Volume != p.Volume || back.Catalogue != p.Catalogue || len(back.Plugins) != len(p.Plugins) || len(back.Logins) != 5 || !back.Logins[4].SendsToCashier {
		t.Fatalf("after JSON: %+v", back)
	}
}
