package movingimage

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://e.video-cdn.net/video/mi987654")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://movingimage.com/imprint")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMetadataJSON(t *testing.T) {
	raw := `{"title":"Enterprise Townhall","duration":1800,"hls_url":"https://e.video-cdn.net/mi987654.m3u8"}`
	info, err := ParseMetadataJSON(raw, "mi987654", "https://e.video-cdn.net/video/mi987654")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Enterprise Townhall" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMetadataJSON(`{}`, "x", "https://movingimage.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
