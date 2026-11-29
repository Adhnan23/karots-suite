package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Demo Room never leaves anything behind: a shop's uploaded files go to a temp folder of its own, emptied
// when the shop starts.
func TestDemoUploadsAreThrowaway(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir := demoUploads(3207)
	if !strings.HasPrefix(dir, os.TempDir()) {
		t.Fatalf("uploads at %s, outside the temp folder", dir)
	}
	os.MkdirAll(filepath.Join(dir, "customerscreen"), 0o755)
	os.WriteFile(filepath.Join(dir, "customerscreen", "old.jpg"), []byte("x"), 0o644)
	if again := demoUploads(3207); again != dir {
		t.Fatalf("another folder for the same shop: %s", again)
	}
	if _, err := os.Stat(filepath.Join(dir, "customerscreen", "old.jpg")); err == nil {
		t.Fatal("a file from the last run is still there")
	}
	if demoUploads(3208) == dir {
		t.Fatal("two shops share one folder")
	}
}
