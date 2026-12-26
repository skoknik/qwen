package clubic

import (
	"net/url"
	"testing"
)

func TestClubicAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.clubic.com/video/test-gpu-462341.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Clubic")
	}
	payload := []byte(`{"title":"Test GPU","duration":510,"poster":"https://img.clubic.com/p.jpg","sources":[{"src":"https://cdn.clubic.com/hd.mp4","quality":"hd","height":1080}]}`)
	info, err := ParseConfigJSON(payload, "462341", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Test GPU" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
