package options

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfigFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config")
	content := `# Пример конфига godl
-f "bv[height<=1080]+ba/b"
-o '%(title)s [%(id)s].%(ext)s'
--add-metadata --embed-thumbnail
`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	args, err := ParseConfigFile(p)
	if err != nil {
		t.Fatalf("ParseConfigFile: %v", err)
	}
	if len(args) != 6 || args[1] != "bv[height<=1080]+ba/b" || args[3] != "%(title)s [%(id)s].%(ext)s" {
		t.Fatalf("неожиданные аргументы: %#v", args)
	}
}
