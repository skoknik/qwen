package hitrecord

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://hitrecord.org/records/2954362")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://hitrecord.org/projects")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseRecordJSON(t *testing.T) {
	raw := `{"title":"Short Film","body":"Collaborative cut","duration":120000,"user":{"username":"creator1"},"source_url":{"mp4_url":"https://cdn.hitrecord.org/2954362.mp4"}}`
	info, err := ParseRecordJSON(raw, "2954362", "https://hitrecord.org/records/2954362")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "creator1" || info.Duration != 120 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseRecordJSON(`{}`, "x", "https://hitrecord.org"); err == nil {
		t.Fatal("expected error for missing mp4_url")
	}
}
