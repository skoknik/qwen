package rentv

import (
	"net/url"
	"testing"
)

func TestRenTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://ren.tv/video/embed/1122334")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для РЕН ТВ")
	}
	payload := []byte(`{"id":1122334,"title":"Новости РЕН ТВ","duration":360,"poster":"https://cdn.ren.tv/p.jpg","src":[{"height":720,"src":"https://cdn.ren.tv/1122334.mp4","type":"video/mp4"}]}`)
	info, err := ParseVideoJSON(payload, "1122334", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Новости РЕН ТВ" || info.Duration != 360 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
