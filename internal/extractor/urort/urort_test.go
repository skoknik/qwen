package urort

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://urort.p3.no/artist/nordic-wave")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://urort.p3.no/om-urort")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTrackJSON(t *testing.T) {
	raw := `{"title":"Fjord Echo","artist":"Nordic Wave","duration":231,"mp3Url":"https://cdn.p3.no/fjord-echo.mp3"}`
	info, err := ParseTrackJSON(raw, "nordic-wave", "https://urort.p3.no/artist/nordic-wave")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Nordic Wave" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTrackJSON(`{}`, "x", "https://urort.p3.no"); err == nil {
		t.Fatal("expected error for empty audio")
	}
}
