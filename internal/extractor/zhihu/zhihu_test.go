package zhihu

import (
	"net/url"
	"testing"
)

func TestZhihuAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.zhihu.com/zvideo/1523456789012345678")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Zhihu")
	}
	payload := []byte(`{"id":"1523456789012345678","title":"Tech Explainer","duration":245.5,"cover_url":"https://pic.zhihu.com/c.jpg","playlist":{"FHD":{"play_url":"https://vdn.zhihu.com/fhd.mp4","format":"mp4","width":1920,"height":1080}}}`)
	info, err := ParseLensJSON(payload, "1523456789012345678", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Tech Explainer" || info.Duration != 245.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
