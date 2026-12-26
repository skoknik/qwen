package cybrary

import (
	"net/url"
	"testing"
)

func TestCybraryAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://app.cybrary.it/browse/video/intro-soc-101")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Cybrary")
	}
	payload := []byte(`{"id":"intro-soc-101","title":"SOC Analyst Intro","duration":640,"hls_url":"https://cdn.cybrary.it/soc.m3u8"}`)
	info, err := ParseActivityJSON(payload, "intro-soc-101", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "SOC Analyst Intro" || info.Duration != 640 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
