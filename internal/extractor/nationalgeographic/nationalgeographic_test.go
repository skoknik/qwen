package nationalgeographic

import (
	"net/url"
	"testing"
)

func TestNationalGeographicAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nationalgeographic.com/video/animals/snow-leopard-himalayas")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для National Geographic")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Snow Leopard in the Himalayas","description":"Rare footage","thumbnailUrl":"https://cdn.natgeo.com/sl.jpg","contentUrl":"https://cdn.natgeo.com/sl.m3u8"}</script>`)
	info, err := ParsePageHTML(html, "snow-leopard-himalayas", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Snow Leopard in the Himalayas" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
