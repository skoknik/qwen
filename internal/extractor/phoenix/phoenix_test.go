package phoenix

import (
	"net/url"
	"testing"
)

func TestPhoenixAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.phoenix.de/sendungen/dokumentationen/europas-kuesten-a-4123456.html")
	if !e.Accept(u) {
		t.Fatal("expected Phoenix URL to be accepted")
	}
	raw := []byte(`{"basename":"4123456","title":"Europas Küsten","duration":2640,"streams":[{"url":"https://rodlzdf-a.akamaihd.net/phoenix/4123456.m3u8","quality":"1080p","type":"hls"}]}`)
	info, err := ParseMediaJSON(raw, "4123456", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Europas Küsten" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
