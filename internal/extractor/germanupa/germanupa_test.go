package germanupa

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://germanupa.de/mediathek/vortrag/ux-research-2025")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://germanupa.de/verein")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTalkJSON(t *testing.T) {
	raw := `{"id":"upa77","title":"UX Research 2025","speaker":"Dr. Meyer","duration":2700,"mp4":"https://cdn.germanupa.de/upa77.mp4"}`
	info, err := ParseTalkJSON(raw, "ux-research-2025", "https://germanupa.de/mediathek/vortrag/ux-research-2025")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "upa77" || info.Uploader != "Dr. Meyer" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTalkJSON(`{}`, "x", "https://germanupa.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
