package alibaba

import (
	"net/url"
	"testing"
)

func TestAlibabaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.alibaba.com/product-detail/cnc-router-machine_1600123456789.html")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Alibaba")
	}
	payload := []byte(`{"globalData":{"product":{"productId":"1600123456789","subject":"CNC Router Showcase","media":{"video":{"duration":75,"posterUrl":"https://sc04.alicdn.com/p.jpg","videoUrl":"https://cloud.video.taobao.com/demo.mp4"}}}}}`)
	info, err := ParseDetailJSON(payload, "1600123456789", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "CNC Router Showcase" || info.Duration != 75 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
