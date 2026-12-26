package threespeak

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://3speak.tv/watch?v=creator/abcdefgh")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://3speak.tv/new")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Decentralized Video"><script>const v = "ipfs://QmTestHash12345/manifest.m3u8";</script>`
	info, err := ParsePage(page, "creator/abcdefgh", "https://3speak.tv/watch?v=creator/abcdefgh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Decentralized Video" || info.Uploader != "creator" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://3speak.tv"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
