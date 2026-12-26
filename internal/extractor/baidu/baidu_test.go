package baidu

import (
	"net/url"
	"testing"
)

func TestBaiduAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://haokan.baidu.com/v?vid=9182736455647382910")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Baidu Video")
	}
	payload := []byte(`{"data":{"apiData":{"curVideoMeta":{"id":"9182736455647382910","title":"Science Short","duration":180,"poster":"https://bd.com/p.jpg","author":"TechLab","clarityUrl":[{"key":"1080p","url":"https://vd3.bdstatic.com/1080.mp4"}]}}}}`)
	info, err := ParseVideoJSON(payload, "9182736455647382910", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Science Short" || info.Uploader != "TechLab" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
