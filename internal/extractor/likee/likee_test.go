package likee

import (
	"net/url"
	"testing"
)

func TestLikeeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://likee.video/@creator/video/7201928374651")
	if !e.Accept(u) {
		t.Fatal("expected likee video URL to be accepted")
	}
	raw := []byte(`{"data":{"videoList":[{"postId":"7201928374651","msgText":"Dance clip","nickname":"Dancer","videoUrl":"https://videos.likee.video/7201928374651.mp4","videoWidth":720,"videoHeight":1280,"playCount":50000,"likeCount":3200,"duration":18}]}}`)
	info, err := ParseVideoJSON(raw, "7201928374651", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Dance clip" || info.ViewCount != 50000 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
