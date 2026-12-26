package ninegag

import (
	"net/url"
	"testing"
)

func TestNineGagAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://9gag.com/gag/a1B2c3D")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для 9GAG")
	}
	payload := []byte(`{"data":{"post":{"id":"a1B2c3D","title":"Cat Jump","images":{"image460sv":{"url":"https://img-9gag-fun.9cache.com/a1B2c3D.mp4","vp9Url":"https://img-9gag-fun.9cache.com/a1B2c3D.webm","width":460,"height":816,"duration":14,"hasAudio":1},"image700":{"url":"https://img-9gag-fun.9cache.com/a1B2c3D.jpg"}}}}}`)
	info, err := ParsePostJSON(payload, "a1B2c3D", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Cat Jump" || info.Duration != 14 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
