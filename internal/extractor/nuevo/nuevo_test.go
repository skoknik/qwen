package nuevo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nuevodevel.com/nuevo/config/42")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.nuevodevel.com/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigXML(t *testing.T) {
	raw := `<config><title>Nuevo Player Clip</title><duration>125</duration><file>https://cdn.example.invalid/sd.mp4</file><filehd>https://cdn.example.invalid/hd.mp4</filehd></config>`
	info, err := ParseConfigXML(raw, "42", "https://www.nuevodevel.com/nuevo/config/42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nuevo Player Clip" || info.Duration != 125 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigXML(`<config></config>`, "x", "https://www.nuevodevel.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
