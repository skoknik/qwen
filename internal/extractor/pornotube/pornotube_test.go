package pornotube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pornotube.com/m/1689755/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.pornotube.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Sample PT Clip","duration":300,"mediaUrl":"https://cdn.example.invalid/1689755.mp4"}`
	info, err := ParseMediaJSON(raw, "1689755", "https://www.pornotube.com/m/1689755/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample PT Clip" || info.Duration != 300 || info.AgeLimit != 18 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://www.pornotube.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
