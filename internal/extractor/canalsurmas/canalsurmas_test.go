package canalsurmas

import (
	"net/url"
	"testing"
)

func TestCanalSurMasAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.canalsurmas.es/videos/144512-andalucia-directo")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для CanalSur Más")
	}
	payload := []byte(`{"id":"144512","title":"Andalucía Directo","duration":3120,"poster":"https://cdn.canalsurmas.es/p.jpg","streams":[{"type":"hls","url":"https://cdn.canalsurmas.es/master.m3u8"}]}`)
	info, err := ParseVideoJSON(payload, "144512", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Andalucía Directo" || info.Duration != 3120 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
