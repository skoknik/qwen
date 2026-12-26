package wat

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wat.tv/embedframe/13450987")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.wat.tv/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaInfoJSON(t *testing.T) {
	raw := `{"media":{"title":"TF1 Replay","duration":1800},"delivery":{"url":"https://cdn.tf1.fr/13450987.m3u8","format":"hls"}}`
	info, err := ParseMediaInfoJSON(raw, "13450987", "https://www.wat.tv/embedframe/13450987")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "TF1 Replay" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaInfoJSON(`{}`, "x", "https://www.wat.tv"); err == nil {
		t.Fatal("expected error for missing delivery url")
	}
}
