package xiaohongshu

import (
	"net/url"
	"testing"
)

func TestXiaohongshuParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.xiaohongshu.com/explore/65f1a2b3c4d5e6f708192a3b")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL xiaohongshu.com/explore/<hex>")
	}
	htmlDoc := `<html><script>window.__INITIAL_STATE__={"note":{"title":"Matcha Recipe","desc":"Home cafe","user":{"nickname":"BaristaLin"},"video":{"media":{"stream":{"h264":[{"masterUrl":"https://sns-video-bd.xhscdn.com/stream/matcha.mp4","width":1080,"height":1920}]}}}}}</script></html>`
	info, err := ParseWebpage(htmlDoc, "65f1a2b3c4d5e6f708192a3b", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Matcha Recipe" || info.Uploader != "BaristaLin" || len(info.Formats) != 1 || info.Formats[0].Height != 1920 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
