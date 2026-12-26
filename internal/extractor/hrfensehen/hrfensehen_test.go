package hrfensehen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hr-fernsehen.de/sendungen-a-z/hessenschau/video-194502.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.hr-fernsehen.de/programm/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"hessenschau kompakt","description":"Nachrichten aus Hessen","duration":845.5,"thumbnail":"https://img.hr.de/thumb.jpg","adaptiveStreamingUrl":"https://cdn.hr.de/master.m3u8","mp4Url":"https://cdn.hr.de/v720.mp4"}`
	info, err := ParseVideoJSON(raw, "video-194502", "https://www.hr-fernsehen.de/video-194502.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "hessenschau kompakt" || len(info.Formats) != 2 || info.Duration != 845.5 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "video-1", "https://www.hr-fernsehen.de"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
