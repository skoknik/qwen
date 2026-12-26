package trueid

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://movie.trueid.net/watch/en-us/AbCdEf123456")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://movie.trueid.net/home")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Bangkok Documentary","duration":3120,"hls":"https://cdn.trueid.net/AbCdEf123456.m3u8"}`
	info, err := ParseVideoJSON(raw, "AbCdEf123456", "https://movie.trueid.net/watch/en-us/AbCdEf123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Bangkok Documentary" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://trueid.net"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
