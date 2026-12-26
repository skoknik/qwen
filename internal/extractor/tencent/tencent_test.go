package tencent

import (
	"net/url"
	"testing"
)

func TestTencentAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://v.qq.com/x/page/a123456789b.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"vl":{"vi":[{"vid":"a123456789b","ti":"Tencent Demo","td":"305.5","fn":"clip.mp4","ul":{"ui":[{"url":"https://cdn.video.qq.com/"}]}}]}}`)
	info, err := ParseGetInfoJSON(raw, "a123456789b", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Tencent Demo" || info.Duration != 305.5 || info.Formats[0].URL != "https://cdn.video.qq.com/clip.mp4" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
