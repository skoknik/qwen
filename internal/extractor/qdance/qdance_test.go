package qdance

import (
	"net/url"
	"testing"
)

func TestQDanceAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.q-dance.com/network/library/defqon1-power-hour")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"data":{"title":"Defqon.1 POWER HOUR","description":"Festival set","durationInSeconds":3600,"thumbnail":"https://cdn.q-dance.com/p.jpg","streamUrl":"https://cdn.q-dance.com/powerhour.m3u8"}}`
	info, err := ParseVideoJSON(raw, "defqon1-power-hour", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Defqon.1 POWER HOUR" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
