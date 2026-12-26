package blogger

import (
	"net/url"
	"testing"
)

func TestBloggerAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.blogger.com/video.g?token=AD6v5dx12345")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Blogger")
	}
	payload := []byte(`{"iframe_id":"BLOGGER-video-123","thumbnail":"https://blogger.com/t.jpg","streams":[{"play_url":"https://googlevideo.com/videoplayback?id=123","format_id":22}]}`)
	info, err := ParseVideoConfigJSON(payload, "AD6v5dx12345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != "BLOGGER-video-123" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
