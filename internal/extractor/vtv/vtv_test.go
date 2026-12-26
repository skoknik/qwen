package vtv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vtv.vn/video/thoi-su-19h-671234.htm")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vtv.vn/lich-phat-song.htm")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Thời sự 19h","duration":2700,"hls":"https://cdn.vtv.vn/671234.m3u8"}`
	info, err := ParseVideoJSON(raw, "671234", "https://vtv.vn/video/thoi-su-19h-671234.htm")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Thời sự 19h" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://vtv.vn"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
