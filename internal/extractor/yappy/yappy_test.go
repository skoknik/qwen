package yappy

import (
	"net/url"
	"testing"
)

func TestYappyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://yappy.media/video/a1b2c3d4e5f6")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Yappy")
	}
	payload := []byte(`{"uuid":"a1b2c3d4e5f6","description":"Short clip","duration":32,"thumbnail":"https://yappy.media/t.jpg","link":"https://cdn.yappy.media/clip.mp4","creator":{"nickname":"alex"}}`)
	info, err := ParseVideoJSON(payload, "a1b2c3d4e5f6", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Short clip" || info.Uploader != "alex" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
