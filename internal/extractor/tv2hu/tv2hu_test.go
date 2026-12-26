package tv2hu

import (
	"net/url"
	"testing"
)

func TestTV2HuAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv2play.hu/tenyek/esti-hirado-2026")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для TV2 Play HU")
	}
	payload := []byte(`{"id":"hu-9988","title":"Tenyek Esti Hirado","length":2100,"imageUrl":"https://tv2play.hu/i.jpg","streamUrl":"https://cdn.tv2play.hu/hu-9988.m3u8"}`)
	info, err := ParseVideoJSON(payload, "hu-9988", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Tenyek Esti Hirado" || info.Duration != 2100 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
