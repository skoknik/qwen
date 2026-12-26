package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverPlugins(t *testing.T) {
	tmp := t.TempDir()
	extDir := filepath.Join(tmp, "extractor")
	ppDir := filepath.Join(tmp, "postprocessor")
	if err := os.MkdirAll(extDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(ppDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(extDir, "custom_site.sh"), []byte("#!/bin/sh\n"), 0o755)
	_ = os.WriteFile(filepath.Join(ppDir, "notify.sh"), []byte("#!/bin/sh\n"), 0o755)

	found, err := Discover([]string{tmp})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("ожидалось 2 плагина, получено %d: %+v", len(found), found)
	}
}
