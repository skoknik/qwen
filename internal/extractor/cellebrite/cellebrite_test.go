package cellebrite

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cellebrite.com/en/forensics-webinar/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://cellebrite.com/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Digital Forensics","duration":1800,"mp4_url":"https://cdn.cellebrite.com/webinar.mp4"}`
	info, err := ParseVideoJSON(raw, "forensics-webinar", "https://cellebrite.com/en/forensics-webinar/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Digital Forensics" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://cellebrite.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
