package godtube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.godtube.com/watch/?v=0C0CNNNU")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.godtube.com/music/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Choir Performance","author":"Grace Choir","duration":245,"file":"https://cdn.godtube.com/0C0CNNNU.mp4"}`
	info, err := ParseMediaJSON(raw, "0C0CNNNU", "https://www.godtube.com/watch/?v=0C0CNNNU")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Choir Performance" || info.Uploader != "Grace Choir" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://www.godtube.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
