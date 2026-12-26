package udemy

import (
	"net/url"
	"testing"
)

func TestUdemyParseLectureJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.udemy.com/course/go-systems/learn/lecture/41234567")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL udemy.com/course/<slug>/learn/lecture/<id>")
	}
	raw := []byte(`{"id":41234567,"title":"Concurrency Patterns","asset":{"time_estimation":780,"stream_urls":{"Video":[{"file":"https://mp4-c.udemycdn.com/41234567_1080.mp4","label":"1080","type":"video/mp4"}]}}}`)
	info, err := ParseLectureJSON(raw, "41234567", u.String())
	if err != nil {
		t.Fatalf("ParseLectureJSON: %v", err)
	}
	if info.Title != "Concurrency Patterns" || info.Duration != 780 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
