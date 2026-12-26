package rokfin

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://rokfin.com/post/123456/podcast-episode")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://rokfin.com/discover")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePostJSON(t *testing.T) {
	raw := `{"content":{"contentTitle":"Podcast Ep","duration":5400,"contentUrl":"https://stream.rokfin.com/123456.m3u8"},"creator":{"username":"host1"}}`
	info, err := ParsePostJSON(raw, "123456", "https://rokfin.com/post/123456/podcast-episode")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "host1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePostJSON(`{}`, "x", "https://rokfin.com"); err == nil {
		t.Fatal("expected error for missing contentUrl")
	}
}
