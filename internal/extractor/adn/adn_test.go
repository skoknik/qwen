package adn

import (
	"net/url"
	"testing"
)

func TestADNAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://animationdigitalnetwork.com/video/my-anime/31415-episode-1")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для ADN")
	}
	payload := []byte(`{"player":{"video":{"id":31415,"title":"Episode 1","duration":1440,"image":"https://adn.fr/i.jpg","links":{"streaming":{"vostf":{"fhd":"https://cdn.adn.fr/31415.m3u8"}}}}}}`)
	info, err := ParseConfigJSON(payload, "31415", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Episode 1" || info.Duration != 1440 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
