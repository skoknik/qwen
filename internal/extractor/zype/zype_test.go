package zype

import (
	"net/url"
	"testing"
)

func TestZypeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.zype.com/embed/5b400b834b32992a310622b9.html?api_key=demo")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Zype")
	}
	payload := []byte(`{"response":{"video":{"_id":"5b400b834b32992a310622b9","title":"Zype Feature","duration":1840,"thumbnails":[{"url":"https://zype.com/t.jpg"}]},"body":{"outputs":[{"name":"m3u8","url":"https://cdn.zype.com/v.m3u8"}]}}}`)
	info, err := ParsePlayerJSON(payload, "5b400b834b32992a310622b9", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Zype Feature" || info.Duration != 1840 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
