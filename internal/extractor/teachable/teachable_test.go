package teachable

import (
	"net/url"
	"testing"
)

func TestTeachableAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://academy.teachable.com/courses/go-mastery/lectures/4812901")
	if !e.Accept(u) {
		t.Fatal("expected teachable lecture URL to be accepted")
	}
	html := `<meta property="og:title" content="Lecture 1: Channels"><div class="wistia_async_ab12cd34ef"></div>`
	info, err := ParseLectureHTML(html, "4812901", u.String())
	if err != nil {
		t.Fatalf("ParseLectureHTML error: %v", err)
	}
	if info.Title != "Lecture 1: Channels" || len(info.Formats) != 1 || info.Formats[0].ID != "wistia" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
