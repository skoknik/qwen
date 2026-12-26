package boosty

import (
	"net/url"
	"testing"
)

func TestBoostyParsePost(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://boosty.to/creator/posts/1234abcd-5678-90ef-1234-567890abcdef")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL boosty.to/<blog>/posts/<id>")
	}
	raw := []byte(`{"id":"1234abcd","title":"Эксклюзив","user":{"name":"Автор"},"data":[{"type":"ok_video","duration":420,"preview":"https://img/p.jpg","playerUrls":[{"type":"full_hd","url":"https://cdn.boosty.to/1080.mp4"},{"type":"hls","url":"https://cdn.boosty.to/master.m3u8"}]}]}`)
	info, err := ParsePostJSON(raw, "1234abcd", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON: %v", err)
	}
	if info.Uploader != "Автор" || len(info.Formats) != 2 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
