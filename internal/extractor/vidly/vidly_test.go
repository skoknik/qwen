package vidly

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vid.ly/5u2h1k")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vid.ly/pricing/enterprise")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Encoded Clip","duration":90,"mp4_url":"https://d3fenhwk93s16g.cloudfront.net/5u2h1k/mp4.mp4"}`
	info, err := ParseMediaJSON(raw, "5u2h1k", "https://vid.ly/5u2h1k")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Encoded Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://vid.ly"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
