package sina

import (
	"net/url"
	"testing"
)

func TestSinaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.sina.com.cn/p/news/2026/412345678.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Sina Video")
	}
	payload := []byte(`{"data":{"video_id":"412345678","title":"Sina Tech Clip","duration":210,"image":"https://sinaimg.cn/i.jpg","videos":[{"definition":"hd","dispatch_result_url":"https://edge.video.sina.com.cn/412345678.mp4"}]}}`)
	info, err := ParseVideoJSON(payload, "412345678", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Sina Tech Clip" || info.Duration != 210 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
