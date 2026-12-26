package magellantv

import (
	"net/url"
	"testing"
)

func TestMagellanTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.magellantv.com/watch/ancient-empires")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для MagellanTV")
	}
	payload := []byte(`{"props":{"pageProps":{"reactContext":{"video":{"id":"v101","title":"Ancient Empires","duration":3100,"imageUrl":"https://magellan.tv/i.jpg","manifestUrl":"https://cdn.magellantv.com/v101.m3u8"}}}}}`)
	info, err := ParseNextDataJSON(payload, "ancient-empires", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Ancient Empires" || info.Duration != 3100 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
