package ndtv

import (
	"net/url"
	"testing"
)

func TestNDTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ndtv.com/video/news/special-report-789123")
	if !e.Accept(u) {
		t.Fatal("expected NDTV URL to be accepted")
	}
	html := []byte(`<script>var __title = 'Special Report'; var __filename = '2024/06/report_789123.mp4';</script>`)
	info, err := ParseHTML(html, "789123", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Title != "Special Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
