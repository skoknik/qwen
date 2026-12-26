package teachingchannel

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.teachingchannel.com/video/inquiry-based-learning-science")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.teachingchannel.com/courses")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"tc901","title":"Inquiry Based Science","duration":480,"hls":"https://cdn.teachingchannel.com/tc901.m3u8"}`
	info, err := ParseVideoJSON(raw, "inquiry-based-learning-science", "https://www.teachingchannel.com/video/inquiry-based-learning-science")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tc901" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.teachingchannel.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
